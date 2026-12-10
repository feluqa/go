package platform

import (
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Info describes the operating system and kernel running a Feluqa app.
// Distribution fields are populated on Linux when os-release is readable.
// DistributionFamily contains a normalized operating-system family on other
// platforms. Unknown or restricted values remain empty or zero.
type Info struct {
	OS                  string        // Go runtime operating-system identifier.
	Architecture        string        // Go runtime architecture identifier.
	Endianness          string        // Native byte order: "little" or "big".
	PointerSize         int           // Size of a pointer in bytes.
	KernelRelease       string        // Kernel release identifier.
	KernelVersion       string        // Kernel build or version description.
	Hostname            string        // Host name when exposed by the operating system.
	Uptime              time.Duration // Time since the current boot, when available.
	Distribution        string        // Linux distribution ID from os-release.
	DistributionFamily  string        // Normalized Linux distribution family.
	DistributionName    string        // Human-readable operating-system name.
	DistributionVersion string        // Distribution version when available.
	Virtualization      string        // Detected hypervisor name; empty when unknown.
	Container           string        // Detected container runtime; empty when not detected.
}

// Current returns best-effort information about the running operating system.
// OS and Architecture use Go's GOOS and GOARCH values. On Linux and Android,
// it also reads distribution, kernel, uptime, and virtualization metadata
// from standard system files.
func Current() Info {
	info := Info{
		OS: runtime.GOOS, Architecture: runtime.GOARCH,
		Endianness: nativeEndianness(), PointerSize: strconv.IntSize / 8,
	}
	return collectSystem(info)
}

// IsOS reports whether the runtime OS matches name, ignoring case.
func (info Info) IsOS(name string) bool {
	return info.OS != "" && name != "" && equalFold(info.OS, name)
}

// IsDistributionFamily reports whether the detected distribution family
// matches name, ignoring case.
func (info Info) IsDistributionFamily(name string) bool {
	return info.DistributionFamily != "" && name != "" && equalFold(info.DistributionFamily, name)
}

func equalFold(left, right string) bool {
	return strings.EqualFold(left, right)
}
