package webmention

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	"github.com/zerok/webmentiond/pkg/shorteners"
	"golang.org/x/net/html"
	"willnorris.com/go/microformats"
)

// specialRanges contains special-use IP ranges that are not covered by the
// netip.Addr helpers but should still be treated as private/invalid for
// webmention verification.
var specialRanges = mustParsePrefixes(
	"0.0.0.0/8",       // "This network" (RFC 791)
	"100.64.0.0/10",   // CGNAT (RFC 6598)
	"192.0.0.0/24",    // IETF protocol assignments (RFC 6890)
	"192.0.2.0/24",    // Documentation (TEST-NET-1, RFC 5737)
	"198.18.0.0/15",   // Benchmarking (RFC 2544)
	"198.51.100.0/24", // Documentation (TEST-NET-2, RFC 5737)
	"203.0.113.0/24",  // Documentation (TEST-NET-3, RFC 5737)
	"240.0.0.0/4",     // Reserved incl. broadcast (RFC 1112)
	"64:ff9b::/96",    // NAT64 can embed any IPv4 address (RFC 6052)
	"64:ff9b:1::/48",  // Local-use NAT64 (RFC 8215)
	"2001::/32",       // Teredo can embed any IPv4 address (RFC 4380)
	"2001:db8::/32",   // IPv6 documentation (RFC 3849)
	"2002::/16",       // 6to4 can embed any IPv4 address (RFC 3056)
)

// mustParsePrefixes parses all given CIDR strings and panics if one of them
// is invalid.
func mustParsePrefixes(cidrs ...string) []netip.Prefix {
	prefixes := make([]netip.Prefix, 0, len(cidrs))
	for _, cidr := range cidrs {
		prefixes = append(prefixes, netip.MustParsePrefix(cidr))
	}
	return prefixes
}

// errPrivateAddress is returned when a connection to a private IP address is
// attempted while those are not allowed.
var errPrivateAddress = errors.New("connection to private IP address blocked")

type VerifyOptions struct {
	MaxRedirects          int
	AllowPrivateAddresses bool

	// isBlockedAddress decides whether a dial target is refused. It is only
	// overridden in tests and defaults to isPrivateIP.
	isBlockedAddress func(netip.AddrPort) bool
}

// Verify uses a basic HTTP client and a default Verifier.
func Verify(ctx context.Context, mention *Mention, configurators ...func(c *VerifyOptions)) error {
	cfg := &VerifyOptions{
		MaxRedirects: 10,
		isBlockedAddress: func(addrPort netip.AddrPort) bool {
			return isPrivateIP(addrPort.Addr())
		},
	}
	for _, c := range configurators {
		c(cfg)
	}
	client := &http.Client{}
	if !cfg.AllowPrivateAddresses {
		client.Transport = newPublicOnlyTransport(cfg.isBlockedAddress)
	}
	client.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if cfg.MaxRedirects > -1 && len(via) > cfg.MaxRedirects {
			return errors.New("too many redirects")
		}
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, mention.Source, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	v := NewVerifier()
	return v.Verify(ctx, resp, resp.Body, mention)
}

// newPublicOnlyTransport returns a transport that refuses to connect to
// addresses for which isBlocked returns true. The check happens on the address
// that is actually dialed (after DNS resolution), so it also covers redirects
// and cannot be bypassed through DNS rebinding.
func newPublicOnlyTransport(isBlocked func(netip.AddrPort) bool) *http.Transport {
	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(network, address string, _ syscall.RawConn) error {
			addrPort, err := netip.ParseAddrPort(address)
			if err != nil {
				return fmt.Errorf("failed to parse dial address %q: %w", address, err)
			}
			if isBlocked(addrPort) {
				return fmt.Errorf("%w: %s", errPrivateAddress, addrPort.Addr())
			}
			return nil
		},
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = dialer.DialContext
	return transport
}

// Verifier is used to check if a given response body produced by
// fetching mention.Source contains a link to mention.Target.
type Verifier interface {
	Verify(ctx context.Context, resp *http.Response, body io.Reader, mention *Mention) error
}

type htmlVerifier struct {
}

func resolveURL(u string, resp *http.Response) (string, error) {
	if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
		return u, nil
	}
	if resp == nil || resp.Request == nil {
		return u, nil
	}
	pu, err := url.Parse(u)
	if err != nil {
		return "", fmt.Errorf("failed to parse relative URL")
	}
	ru := resp.Request.URL.ResolveReference(pu)
	if ru == nil {
		return "", fmt.Errorf("failed to resolve URL")
	}
	return ru.String(), nil
}

// isPrivateIP checks if the given IP address is a private IP address,
// including RFC 1918 private ranges, loopback, link-local, and additional
// special-use ranges that should not be publicly routed.
func isPrivateIP(ip netip.Addr) bool {
	// IPv4-mapped IPv6 addresses (::ffff:a.b.c.d) are checked as IPv4:
	ip = ip.Unmap()
	if !ip.IsValid() ||
		ip.IsLoopback() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() ||
		ip.IsPrivate() ||
		ip.IsMulticast() ||
		ip.IsUnspecified() {
		return true
	}
	for _, prefix := range specialRanges {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}

func (v *htmlVerifier) Verify(ctx context.Context, resp *http.Response, body io.Reader, mention *Mention) error {
	var tokenBuffer bytes.Buffer
	var mfBuffer bytes.Buffer
	sourceURL, err := url.Parse(mention.Source)
	if err != nil {
		return err
	}
	io.Copy(io.MultiWriter(&tokenBuffer, &mfBuffer), body)
	tokenizer := html.NewTokenizer(&tokenBuffer)
	mf := microformats.Parse(&mfBuffer, sourceURL)
	inTitle := false
	inAudio := false
	inVideo := false
	title := ""
	elementStack := make([]string, 0, 10)
	u, err := url.Parse(mention.Source)
	if err == nil {
		title = u.Hostname()
	}
	var contentOK bool
loop:
	for {
		tt := tokenizer.Next()
		switch tt {
		case html.TextToken:
			if inTitle {
				title = strings.TrimSpace(string(tokenizer.Text()))
			}
		case html.EndTagToken:
			elementStack = elementStack[0 : len(elementStack)-1]
			tagName, _ := tokenizer.TagName()
			switch string(tagName) {
			case "title":
				inTitle = false
			case "audio":
				inAudio = false
			case "video":
				inVideo = false
			}
		case html.ErrorToken:
			err := tokenizer.Err()
			if err == io.EOF {
				break loop
			}
			return err
		case html.SelfClosingTagToken:
			fallthrough
		case html.StartTagToken:
			tagName, _ := tokenizer.TagName()
			elementStack = append(elementStack, string(tagName))
			switch string(tagName) {
			case "title":
				if hasStackParents(elementStack, []string{"html", "head"}) {
					inTitle = true
				}
			case "audio":
				inAudio = true
			case "video":
				inVideo = true
			case "source":
				if inVideo || inAudio {
					src, err := resolveURL(getAttr(tokenizer, "src"), resp)
					if err != nil {
						continue
					}
					if src == mention.Target {
						mention.Title = title
						contentOK = true
						continue
					}
					link, err := shorteners.Resolve(ctx, src)
					if err != nil {
						continue
					}
					if link == mention.Target {
						mention.Title = title
						contentOK = true
						continue
					}
				}
			case "img":
				src, err := resolveURL(getAttr(tokenizer, "src"), resp)
				if err != nil {
					continue
				}
				if src == mention.Target {
					mention.Title = title
					contentOK = true
					continue
				}
				link, err := shorteners.Resolve(ctx, src)
				if err != nil {
					continue
				}
				if link == mention.Target {
					mention.Title = title
					contentOK = true
					continue
				}
			case "a":
				href, err := resolveURL(getAttr(tokenizer, "href"), resp)
				if err != nil {
					continue
				}
				if href == mention.Target {
					mention.Title = title
					contentOK = true
					continue
				}
				link, err := shorteners.Resolve(ctx, href)
				if err != nil {
					continue
				}
				if link == mention.Target {
					mention.Title = title
					contentOK = true
					continue
				}
			}

		}
	}
	if !contentOK {
		return fmt.Errorf("target not found in content")
	}
	mfFillMentionFromData(mention, mf)
	if mention.RSVP != "" {
		mention.Type = "rsvp"
	}
	return nil
}

func mfFillMentionFromData(mention *Mention, mf *microformats.Data) {
	for _, i := range mf.Items {
		mfFillMention(mention, i)
	}
}

func mfVerifyInCite(mfs []interface{}, target string) bool {
	for _, comment := range mfs {
		if cmt, ok := comment.(*microformats.Microformat); ok {
			if mfHasType(cmt, "h-cite") {
				if urls, ok := cmt.Properties["url"]; ok && len(urls) > 0 {
					for _, url := range urls {
						if url == target {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

func mfFillMention(mention *Mention, mf *microformats.Microformat) bool {
	if mfHasType(mf, "h-entry") {
		if name, ok := mf.Properties["name"]; ok && len(name) > 0 {
			mention.Title = name[0].(string)
		}
		if commented, ok := mf.Properties["in-reply-to"]; ok && len(commented) > 0 {
			if commentedItem, ok := commented[0].(string); ok && commentedItem == mention.Target {
				mention.Type = "comment"
			}
			// This should implement the h-cite approach of responses
			// (https://indieweb.org/comments#How_to_markup):
			if mfVerifyInCite(commented, mention.Target) {
				mention.Type = "comment"
			}
		}
		if commented, ok := mf.Properties["like-of"]; ok && len(commented) > 0 {
			if commentedItem, ok := commented[0].(string); ok && commentedItem == mention.Target {
				mention.Type = "like"
			}
			// This should implement the h-cite approach of likes
			// (https://indieweb.org/like#mark_up_and_post_a_like):
			if mfVerifyInCite(commented, mention.Target) {
				mention.Type = "like"
			}
		}
		if rsvp, ok := mf.Properties["rsvp"]; ok && len(rsvp) > 0 {
			mention.RSVP = rsvp[0].(string)
		}
		if contents, ok := mf.Properties["content"]; ok && len(contents) > 0 {
			if content, ok := contents[0].(map[string]string); ok {
				if contentValue, ok := content["value"]; ok {
					mention.Content = contentValue
				}
			}
		}
		if authors, ok := mf.Properties["author"]; ok && len(authors) > 0 {
			if author, ok := authors[0].(*microformats.Microformat); ok {
				if names, ok := author.Properties["name"]; ok && len(names) > 0 {
					mention.AuthorName = names[0].(string)
				}
			}
		}
		return true
	} else if len(mf.Children) > 0 {
		for _, m := range mf.Children {
			if mfFillMention(mention, m) {
				return true
			}
		}
	}
	return false
}

func mfHasType(mf *microformats.Microformat, typ string) bool {
	for _, t := range mf.Type {
		if typ == t {
			return true
		}
	}
	return false
}

// NewVerifier creates a new verifier instance.
func NewVerifier() Verifier {
	return &htmlVerifier{}
}

func getAttr(tokenizer *html.Tokenizer, attr string) string {
	var result string
	for {
		key, value, more := tokenizer.TagAttr()
		if string(key) == attr {
			result = string(value)
		}
		if !more {
			break
		}
	}
	return result
}

func hasStackParents(elementStack, parents []string) bool {
	if len(parents) >= len(elementStack) {
		return false
	}
	for idx, parent := range parents {
		if elementStack[idx] != parent {
			return false
		}
	}
	return true
}
