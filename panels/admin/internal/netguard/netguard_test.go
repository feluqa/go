package netguard

import (
	"net/netip"
	"testing"
)

func TestOnlyPublicAddressesAreFetched(t *testing.T) {
	for addr, want := range map[string]bool{
		"93.184.216.34": true, "2606:4700::1111": true,
		"127.0.0.1": false, "10.0.0.1": false, "192.168.1.1": false, "169.254.169.254": false,
		"100.64.0.1": false, "0.1.2.3": false, "198.18.0.1": false, "::1": false, "fd00::1": false,
		"::ffff:127.0.0.1": false, "64:ff9b::a9fe:a9fe": false, "64:ff9b::5db8:d822": true,
	} {
		if got := PublicAddr(netip.MustParseAddr(addr)); got != want {
			t.Errorf("PublicAddr(%s) = %v, want %v", addr, got, want)
		}
	}
}
