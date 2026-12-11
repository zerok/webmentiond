package webmention_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"github.com/zerok/webmentiond/pkg/webmention"
)

func TestVerify(t *testing.T) {
	t.Run("handle redirects", func(t *testing.T) {
		ctx := t.Context()
		router := chi.NewRouter()
		router.Get("/initial", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/actual", http.StatusTemporaryRedirect)
		})
		router.Get("/actual", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "<html><body><a href=\"https://zerokspot.com/notes/2020/09/09/podcasts-darknet-diaries/\">text</a></body></html>")
		})
		server := httptest.NewServer(router)
		defer server.Close()
		mention := &webmention.Mention{
			Source: fmt.Sprintf("%s/initial", server.URL),
			Target: "https://zerokspot.com/notes/2020/09/09/podcasts-darknet-diaries/",
		}

		// It should fail if no redirects are allowed
		err := webmention.Verify(ctx, mention, func(o *webmention.VerifyOptions) {
			o.MaxRedirects = 0
			o.AllowPrivateAddresses = true
		})
		require.Error(t, err)

		// It should work if -1 redirects (infinite) redirects are allowed
		err = webmention.Verify(ctx, mention, func(o *webmention.VerifyOptions) {
			o.MaxRedirects = -1
			o.AllowPrivateAddresses = true
		})
		require.NoError(t, err)
	})
	t.Run("reject private IP in initial URL", func(t *testing.T) {
		ctx := t.Context()

		// Test cases covering all private/special-use IP ranges
		tests := map[string]struct {
			ip string
		}{
			"RFC1918 10.0.0.0/8":                       {ip: "10.0.0.1"},
			"RFC1918 172.16.0.0/12":                    {ip: "172.16.0.1"},
			"RFC1918 192.168.0.0/16":                   {ip: "192.168.0.1"},
			"loopback 127.0.0.0/8":                     {ip: "127.0.0.1"},
			"link-local 169.254.0.0/16":                {ip: "169.254.0.1"},
			"CGNAT 100.64.0.0/10":                      {ip: "100.64.0.1"},
			"benchmarking 198.18.0.0/15":               {ip: "198.18.0.1"},
			"benchmarking 198.19.0.0/15":               {ip: "198.19.255.255"},
			"documentation TEST-NET-1 192.0.0.0/24":    {ip: "192.0.0.1"},
			"documentation TEST-NET-2 192.0.2.0/24":    {ip: "192.0.2.1"},
			"documentation TEST-NET-3 198.51.100.0/24": {ip: "198.51.100.1"},
			"documentation 203.0.113.0/24":             {ip: "203.0.113.1"},
			"documentation IPv6 2001:db8::/32":         {ip: "[2001:db8::1]"},
			"unspecified":                              {ip: "0.0.0.0"},
			"multicast":                                {ip: "224.0.0.1"},
			"this network 0.0.0.0/8":                   {ip: "0.0.0.1"},
			"reserved 240.0.0.0/4":                     {ip: "240.0.0.1"},
			"broadcast":                                {ip: "255.255.255.255"},
			"IPv6 loopback":                            {ip: "[::1]"},
			"IPv6 unique local fc00::/7":               {ip: "[fd00::1]"},
			"IPv6 link-local fe80::/10":                {ip: "[fe80::1]"},
			"IPv4-mapped loopback":                     {ip: "[::ffff:127.0.0.1]"},
			"NAT64 64:ff9b::/96":                       {ip: "[64:ff9b::a00:1]"},
			"6to4 2002::/16":                           {ip: "[2002:a00:1::1]"},
			"Teredo 2001::/32":                         {ip: "[2001:0:4136:e378:8000:63bf:3fff:fdd2]"},
		}

		for name, tt := range tests {
			t.Run(name, func(t *testing.T) {
				mention := &webmention.Mention{
					Source: fmt.Sprintf("http://%s/page", tt.ip),
					Target: "https://target.com",
				}

				err := webmention.Verify(ctx, mention, func(o *webmention.VerifyOptions) {
					o.AllowPrivateAddresses = false
				})
				require.Error(t, err)
				require.Contains(t, err.Error(), "private IP address")
			})
		}

		// Also verify that localhost (used by httptest) is rejected when not allowed
		t.Run("localhost via httptest", func(t *testing.T) {
			ctx := t.Context()
			router := chi.NewRouter()
			router.Get("/page", func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, "<html><body><a href=\"https://target.com\">text</a></body></html>")
			})
			server := httptest.NewServer(router)
			defer server.Close()
			mention := &webmention.Mention{
				Source: fmt.Sprintf("%s/page", server.URL),
				Target: "https://target.com",
			}

			// It should fail if private IPs are not allowed (server is on localhost)
			err := webmention.Verify(ctx, mention, func(o *webmention.VerifyOptions) {
				o.AllowPrivateAddresses = false
			})
			require.Error(t, err)
			require.Contains(t, err.Error(), "private IP address")

			// It should work if private IPs are allowed
			err = webmention.Verify(ctx, mention, func(o *webmention.VerifyOptions) {
				o.AllowPrivateAddresses = true
			})
			require.NoError(t, err)
		})
	})
	t.Run("reject private IP in redirect", func(t *testing.T) {
		ctx := t.Context()
		// The redirect target serves a valid page so that the only reason
		// for a failure can be the blocked redirect:
		targetRouter := chi.NewRouter()
		targetRouter.Get("/page", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "<html><body><a href=\"https://target.com\">text</a></body></html>")
		})
		target := httptest.NewServer(targetRouter)
		defer target.Close()
		sourceRouter := chi.NewRouter()
		sourceRouter.Get("/first", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, fmt.Sprintf("%s/page", target.URL), http.StatusTemporaryRedirect)
		})
		source := httptest.NewServer(sourceRouter)
		defer source.Close()
		mention := &webmention.Mention{
			Source: fmt.Sprintf("%s/first", source.URL),
			Target: "https://target.com",
		}
		sourceAddr := netip.MustParseAddrPort(source.Listener.Addr().String())
		targetAddr := netip.MustParseAddrPort(target.Listener.Addr().String())

		// It should fail if only the source is treated as public
		err := webmention.Verify(ctx, mention, webmention.WithBlockedAddressCheck(func(addrPort netip.AddrPort) bool {
			return addrPort != sourceAddr
		}))
		require.ErrorIs(t, err, webmention.ErrPrivateAddress)

		// It should work if both source and redirect target are treated as public
		err = webmention.Verify(ctx, mention, webmention.WithBlockedAddressCheck(func(addrPort netip.AddrPort) bool {
			return addrPort != sourceAddr && addrPort != targetAddr
		}))
		require.NoError(t, err)
	})
	t.Run("accept private IP when allowed", func(t *testing.T) {
		ctx := t.Context()
		router := chi.NewRouter()
		router.Get("/page", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "<html><body><a href=\"https://target.com\">text</a></body></html>")
		})
		server := httptest.NewServer(router)
		defer server.Close()
		mention := &webmention.Mention{
			Source: fmt.Sprintf("%s/page", server.URL),
			Target: "https://target.com",
		}

		// It should work if private IPs are allowed (server is on localhost)
		err := webmention.Verify(ctx, mention, func(o *webmention.VerifyOptions) {
			o.AllowPrivateAddresses = true
		})
		require.NoError(t, err)
	})
	t.Run("link exists", func(t *testing.T) {
		ctx := t.Context()
		v := webmention.NewVerifier()
		mention := webmention.Mention{
			Source: "...",
			Target: "https://target.com",
		}
		err := v.Verify(ctx, nil, bytes.NewBufferString("<html><body><a href=\"https://something-else.com\">link</a><a href=\"https://target.com\">link</a></body></html>"), &mention)
		require.NoError(t, err)
	})
	// If the link to be verified is only available as relative
	// URL, then we can extrapolate the full URL from the rest of
	// the request/response:
	t.Run("link exists (relative)", func(t *testing.T) {
		ctx := t.Context()
		v := webmention.NewVerifier()
		mention := webmention.Mention{
			Source: "https://source.com/",
			Target: "https://source.com/target",
		}
		resp := http.Response{
			Request: httptest.NewRequest(http.MethodGet, "https://source.com", nil),
		}
		err := v.Verify(ctx, &resp, bytes.NewBufferString("<html><body><a href=\"https://something-else.com\">link</a><a href=\"/target\">link</a></body></html>"), &mention)
		require.NoError(t, err)
	})
	t.Run("link only in text", func(t *testing.T) {
		ctx := t.Context()
		v := webmention.NewVerifier()
		mention := webmention.Mention{
			Source: "...",
			Target: "https://target.com",
		}
		err := v.Verify(ctx, nil, bytes.NewBufferString("<html><body>https://something-else.com https://target.com</body></html>"), &mention)
		require.Error(t, err)
	})
	t.Run("t.co link", func(t *testing.T) {
		ctx := t.Context()
		v := webmention.NewVerifier()
		mention := webmention.Mention{
			Source: "...",
			Target: "https://zerokspot.com/weblog/2022/03/25/pogo-podman-executor-gitlab/",
		}
		err := v.Verify(ctx, nil, bytes.NewBufferString("<html><body><a href=\"https://t.co/JqumM1uaVE\">link</a></body></html>"), &mention)
		require.NoError(t, err)
	})
	t.Run("link doesn't exists", func(t *testing.T) {
		ctx := t.Context()
		v := webmention.NewVerifier()
		mention := webmention.Mention{
			Source: "...",
			Target: "https://target.com",
		}
		err := v.Verify(ctx, nil, bytes.NewBufferString("<html><body><a href=\"https://something-else.com\">link</a></body></html>"), &mention)
		require.Error(t, err)
	})

	t.Run("title-extraction", func(t *testing.T) {
		// SVG elements can also contain a title (as can others). We want only
		// the <title> in the html > head to be considered:
		t.Run("title-must-be-in-head", func(t *testing.T) {
			ctx := t.Context()
			v := webmention.NewVerifier()
			mention := webmention.Mention{
				Source: "...",
				Target: "https://target.com",
			}
			err := v.Verify(ctx, nil, bytes.NewBufferString("<html><head><title>Sample title</title></head><body><title>Wrong title</title><a href=\"https://something-else.com\">link</a><a href=\"https://target.com\">link</a></body></html>"), &mention)
			require.NoError(t, err)
			require.Equal(t, "Sample title", mention.Title)
		})
		t.Run("title-present", func(t *testing.T) {
			ctx := t.Context()
			v := webmention.NewVerifier()
			mention := webmention.Mention{
				Source: "...",
				Target: "https://target.com",
			}
			err := v.Verify(ctx, nil, bytes.NewBufferString("<html><head><title>Sample title</title></head><body><a href=\"https://something-else.com\">link</a><a href=\"https://target.com\">link</a></body></html>"), &mention)
			require.NoError(t, err)
			require.Equal(t, "Sample title", mention.Title)
		})
		// If no title is present, the domain name should be used as title:
		t.Run("title-missing", func(t *testing.T) {
			ctx := t.Context()
			v := webmention.NewVerifier()
			mention := webmention.Mention{
				Source: "https://source.com",
				Target: "https://target.com",
			}
			err := v.Verify(ctx, nil, bytes.NewBufferString("<html><head></head><body><a href=\"https://something-else.com\">link</a><a href=\"https://target.com\">link</a></body></html>"), &mention)
			require.NoError(t, err)
			require.Equal(t, "source.com", mention.Title)
		})
	})

	t.Run("h-entry-extraction", func(t *testing.T) {
		ctx := t.Context()
		v := webmention.NewVerifier()
		mention := webmention.Mention{
			Source: "...",
			Target: "https://target.com",
		}
		err := v.Verify(ctx, nil, bytes.NewBufferString("<html><head><title>Sample title</title></head><body><div class=\"h-entry\"><h1 class=\"p-name\">Actual title</h1><a href=\"/\" class=\"u-author h-card\">Author</a><div class=\"e-content\"><p>content</p> <p>next</p></div><a href=\"https://something-else.com\">link</a><a class=\"u-in-reply-to\" href=\"https://target.com\">link</a></div></body></html>"), &mention)
		require.NoError(t, err)
		require.Equal(t, "Actual title", mention.Title)
		require.Equal(t, "content next", mention.Content)
		require.Equal(t, "Author", mention.AuthorName)
		require.Equal(t, "comment", mention.Type)
	})

	t.Run("comment-with-cite", func(t *testing.T) {
		ctx := t.Context()
		v := webmention.NewVerifier()
		mention := webmention.Mention{
			Source: "...",
			Target: "https://target.com",
		}
		err := v.Verify(ctx, nil, bytes.NewBufferString("<html><head><title>Sample title</title></head><body><div class=\"h-entry\"><h1 class=\"p-name\">Actual title</h1><a href=\"/\" class=\"u-author h-card\">Author</a><div class=\"e-content\"><p>content</p> <p>next</p></div><div class=\"h-cite u-in-reply-to\"><a href=\"https://something-else.com\">link</a><a class=\"u-url\" href=\"https://target.com\">link</a></div></div></body></html>"), &mention)
		require.NoError(t, err)
		require.Equal(t, "Actual title", mention.Title)
		require.Equal(t, "content next", mention.Content)
		require.Equal(t, "Author", mention.AuthorName)
		require.Equal(t, "comment", mention.Type)
	})

	t.Run("rsvp-extraction", func(t *testing.T) {
		ctx := t.Context()
		v := webmention.NewVerifier()
		t.Run("non-data", func(t *testing.T) {
			mention := webmention.Mention{
				Source: "...",
				Target: "https://target.com",
			}
			err := v.Verify(ctx, nil, bytes.NewBufferString("<html><head><title>Sample title</title></head><body><div class=\"h-entry\"><h1 class=\"p-name\">Actual title</h1><a href=\"/\" class=\"u-author h-card\">Author</a><div class=\"e-content\"><p>content</p> <p>next</p></div><span class=\"p-rsvp\">yes</span><a class=\"u-in-reply-to\" href=\"https://something-else.com\">link</a><a href=\"https://target.com\">link</a></div></body></html>"), &mention)
			require.NoError(t, err)
			require.Equal(t, "rsvp", mention.Type)
			require.Equal(t, "yes", mention.RSVP)
		})
		t.Run("data", func(t *testing.T) {
			mention := webmention.Mention{
				Source: "...",
				Target: "https://target.com",
			}
			err := v.Verify(ctx, nil, bytes.NewBufferString("<html><head><title>Sample title</title></head><body><div class=\"h-entry\"><h1 class=\"p-name\">Actual title</h1><a href=\"/\" class=\"u-author h-card\">Author</a><div class=\"e-content\"><p>content</p> <p>next</p></div><data class=\"p-rsvp\" value=\"yes\">I'll be there!</data><a class=\"u-in-reply-to\" href=\"https://something-else.com\">link</a><a href=\"https://target.com\">link</a></div></body></html>"), &mention)
			require.NoError(t, err)
			require.Equal(t, "rsvp", mention.Type)
			require.Equal(t, "yes", mention.RSVP)
		})
	})
	t.Run("like", func(t *testing.T) {
		ctx := t.Context()
		v := webmention.NewVerifier()
		mention := webmention.Mention{
			Source: "...",
			Target: "https://target.com",
		}
		err := v.Verify(ctx, nil, bytes.NewBufferString("<html><body class=\"h-entry\"><a href=\"https://something-else.com\">link</a><a href=\"https://target.com\" class=\"u-like-of\">link</a></body></html>"), &mention)
		require.NoError(t, err)
		require.Equal(t, "like", mention.Type)
	})
	t.Run("like-in-cite", func(t *testing.T) {
		ctx := t.Context()
		v := webmention.NewVerifier()
		mention := webmention.Mention{
			Source: "...",
			Target: "https://target.com",
		}
		err := v.Verify(ctx, nil, bytes.NewBufferString("<html><body class=\"h-entry\"><div class=\"h-cite u-like-of\"><a href=\"https://something-else.com\">link</a><a href=\"https://target.com\" class=\"u-url\">link</a></div></body></html>"), &mention)
		require.NoError(t, err)
		require.Equal(t, "like", mention.Type)
	})
	t.Run("like of something else", func(t *testing.T) {
		ctx := t.Context()
		v := webmention.NewVerifier()
		mention := webmention.Mention{
			Source: "...",
			Target: "https://target.com",
		}
		err := v.Verify(ctx, nil, bytes.NewBufferString("<html><body class=\"h-entry\"><a href=\"https://something-else.com\" class=\"u-like-of\">link</a><a href=\"https://target.com\">link</a></body></html>"), &mention)
		require.NoError(t, err)
		require.Equal(t, "", mention.Type)
	})
}
