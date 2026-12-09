package admin

import "testing"

func TestAClaimedTypeNeedsItsSignature(t *testing.T) {
	cases := []struct {
		data, claimed, want string
	}{
		{"hello world", "image/png", "application/octet-stream"},
		{"MZ\x90\x00\x03\x00\x00\x00", "application/pdf", "application/octet-stream"},
		{"MZ\x90\x00\x03\x00\x00\x00", "text/plain", "application/octet-stream"},
		{"name,age\nada,36\n", "text/csv", "text/csv"},
		{`{"a":1}`, "application/json", "application/json"},
		{"%PDF-1.7", "image/png", "application/pdf"},
		{"plain", "", "application/octet-stream"},
	}
	for _, c := range cases {
		if got := sniffMime([]byte(c.data), c.claimed); got != c.want {
			t.Errorf("sniffMime(%q, %q) = %q, want %q", c.data, c.claimed, got, c.want)
		}
	}
}
