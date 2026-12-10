package platform

import "testing"

func TestParseOSRelease(t *testing.T) {
	info := parseOSRelease(Info{OS: OSLinux, Architecture: "amd64"}, []byte(`NAME="Debian GNU/Linux"
ID=debian
VERSION_ID="13"
PRETTY_NAME="Debian GNU/Linux 13 (trixie)"
ID_LIKE="debian"
`))
	if info.Distribution != "debian" || info.DistributionFamily != FamilyDebian {
		t.Fatalf("distribution = %q/%q", info.Distribution, info.DistributionFamily)
	}
	if info.DistributionName != "Debian GNU/Linux 13 (trixie)" || info.DistributionVersion != "13" {
		t.Fatalf("distribution metadata = %q/%q", info.DistributionName, info.DistributionVersion)
	}
}

func TestUbuntuUsesDebianFamily(t *testing.T) {
	info := parseOSRelease(Info{}, []byte("ID=ubuntu\nID_LIKE=debian\n"))
	if !info.IsDistributionFamily(FamilyDebian) {
		t.Fatalf("Ubuntu family = %q", info.DistributionFamily)
	}
}
