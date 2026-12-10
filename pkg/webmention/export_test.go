package webmention

import "net/netip"

// ErrPrivateAddress exposes errPrivateAddress to the webmention_test package.
var ErrPrivateAddress = errPrivateAddress

// WithBlockedAddressCheck replaces the check that decides which dial targets
// are refused when private addresses are not allowed.
func WithBlockedAddressCheck(f func(netip.AddrPort) bool) func(*VerifyOptions) {
	return func(o *VerifyOptions) {
		o.isBlockedAddress = f
	}
}
