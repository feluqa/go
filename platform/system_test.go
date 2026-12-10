package platform

import (
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestParseOSRelease(t *testing.T) {
	info := parseOSRelease([]byte("# comment\nNAME=Debian GNU/Linux\nID=debian\nVERSION_ID=13\nPRETTY_NAME=\"Debian GNU/Linux 13 (trixie)\"\n"))
	if info.Distribution != "debian" || info.DistributionFamily != FamilyDebian {
		t.Fatalf("distribution = %q/%q", info.Distribution, info.DistributionFamily)
	}
	if info.DistributionName != "Debian GNU/Linux 13 (trixie)" || info.DistributionVersion != "13" {
		t.Fatalf("release = %q/%q", info.DistributionName, info.DistributionVersion)
	}
}

func TestDistributionFamilies(t *testing.T) {
	tests := []struct{ id, likes, want string }{
		{"ubuntu", "debian", FamilyDebian},
		{"rocky", "rhel fedora", FamilyRHEL},
		{"fedora", "", FamilyFedora},
		{"manjaro", "arch", FamilyArch},
		{"opensuse-tumbleweed", "suse", FamilySUSE},
		{"alpine", "", FamilyAlpine},
		{"gentoo", "", FamilyGentoo},
		{"nixos", "", FamilyNixOS},
		{"void", "", FamilyVoid},
		{"slackware", "", FamilySlackware},
		{"unknown-os", "custom parent", "custom"},
	}
	for _, test := range tests {
		got := distributionFamily(test.id, splitWords(test.likes))
		if got != test.want {
			t.Errorf("distributionFamily(%q, %q) = %q; want %q", test.id, test.likes, got, test.want)
		}
	}
}

func TestCurrentInfoUsesRuntimeIdentity(t *testing.T) {
	info := Current()
	if info.OS != runtime.GOOS || info.Architecture != runtime.GOARCH {
		t.Fatalf("runtime identity = %q/%q", info.OS, info.Architecture)
	}
	if !info.IsOS(runtime.GOOS) {
		t.Fatalf("IsOS(%q) returned false", runtime.GOOS)
	}
	if !IsUnix(OSLinux) || !IsUnix(OSDarwin) || IsUnix(OSWindows) {
		t.Fatal("IsUnix returned an unexpected result")
	}
	if !IsMobile(OSAndroid) || !IsMobile(OSIOS) || IsMobile(OSLinux) {
		t.Fatal("IsMobile returned an unexpected result")
	}
}

func TestParseUptime(t *testing.T) {
	if got := parseUptime([]byte("12345.50 9876.25\n")); got != 12345*time.Second+500*time.Millisecond {
		t.Fatalf("uptime = %s", got)
	}
	for _, invalid := range []string{"", "nope", "-1.5 0"} {
		if got := parseUptime([]byte(invalid)); got != 0 {
			t.Errorf("parseUptime(%q) = %s; want 0", invalid, got)
		}
	}
}

func TestParseBootTime(t *testing.T) {
	now := time.Unix(1_700_000_100, 0)
	got := parseBootTime("{ sec = 1700000000, usec = 0 }", now)
	if got != 100*time.Second {
		t.Fatalf("boot time age = %s", got)
	}
	if got := parseBootTime("invalid", now); got != 0 {
		t.Fatalf("invalid boot time = %s", got)
	}
}

func splitWords(value string) []string {
	if value == "" {
		return nil
	}
	return strings.Fields(value)
}
