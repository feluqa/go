// Package netguard is the SSRF policy shared by the MCP {url} uploads and the
// media library's URL import: only public addresses are dialled, checked at
// dial time so redirects and DNS rebinding are covered too.
package netguard

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

// deniedPrefixes are non-public ranges the netip predicates do not cover.
var deniedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
}

var nat64 = netip.MustParsePrefix("64:ff9b::/96")

// ErrNonPublic is the dial error for a loopback, private or reserved address.
var ErrNonPublic = errors.New("panel: refusing a non-public address")

// PublicAddr is whether ip is a public unicast address; an IPv4 embedded in the
// NAT64 prefix is judged as that IPv4.
func PublicAddr(ip netip.Addr) bool {
	ip = ip.Unmap()
	if nat64.Contains(ip) {
		raw := ip.As16()
		ip = netip.AddrFrom4([4]byte{raw[12], raw[13], raw[14], raw[15]})
	}
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	for _, prefix := range deniedPrefixes {
		if prefix.Contains(ip) {
			return false
		}
	}

	return true
}

// NewHTTP is an HTTP client that dials public addresses only. A nil checkRedirect
// follows redirects (each hop is dial-checked too).
func NewHTTP(timeout time.Duration, checkRedirect func(*http.Request, []*http.Request) error) *http.Client {
	return &http.Client{
		Timeout:       timeout,
		CheckRedirect: checkRedirect,
		Transport: &http.Transport{
			// No proxy: the dial-time check must see the real destination.
			Proxy: nil,
			DialContext: (&net.Dialer{
				Timeout: 10 * time.Second,
				Control: func(_, address string, _ syscall.RawConn) error {
					host, _, err := net.SplitHostPort(address)
					if err != nil {
						return err
					}
					ip, err := netip.ParseAddr(host)
					if err != nil || !PublicAddr(ip) {
						return ErrNonPublic
					}

					return nil
				},
			}).DialContext,
		},
	}
}
