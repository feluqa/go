// Package platform reports host-system, hardware, memory, and user-directory
// information for Feluqa applications.
//
// It uses the Go standard library only. Collection is best-effort: fields that
// are unavailable or restricted by the host remain empty or zero. The package
// never reads hardware serial numbers, UUIDs, machine identifiers, or MAC
// addresses.
//
// The main entry points are Current, CurrentMachine, CurrentMemory, and
// UserDirs. Parsing helpers are platform-independent so their behavior can be
// tested on any host operating system.
package platform

import (
	"encoding/binary"
	"strconv"
	"strings"
)

// Operating-system identifiers use Go's GOOS names.
const (
	OSLinux   = "linux"
	OSWindows = "windows"
	OSDarwin  = "darwin"
	OSFreeBSD = "freebsd"
	OSAndroid = "android"
	OSIOS     = "ios"
)

// Distribution-family identifiers group related Linux distributions.
const (
	FamilyDebian    = "debian"
	FamilyRHEL      = "rhel"
	FamilyFedora    = "fedora"
	FamilyArch      = "arch"
	FamilySUSE      = "suse"
	FamilyAlpine    = "alpine"
	FamilyGentoo    = "gentoo"
	FamilyNixOS     = "nixos"
	FamilyVoid      = "void"
	FamilySlackware = "slackware"
	FamilyFreeBSD   = "freebsd"
	FamilyWindows   = "windows"
	FamilyMacOS     = "macos"
	FamilyIOS       = "ios"
	FamilyAndroid   = "android"
)

// IsMobile reports whether goos names Android or iOS.
func IsMobile(goos string) bool {
	return goos == OSAndroid || goos == OSIOS
}

// IsUnix reports whether goos names a Unix-like operating system.
func IsUnix(goos string) bool {
	switch goos {
	case OSLinux, OSDarwin, OSFreeBSD, OSAndroid, OSIOS,
		"openbsd", "netbsd", "dragonfly", "solaris", "illumos", "aix":
		return true
	default:
		return false
	}
}

// firstLine returns the first line of value with surrounding space removed.
func firstLine(value string) string {
	line, _, _ := strings.Cut(value, "\n")
	return strings.TrimSpace(line)
}

// firstNonEmpty returns the first value that is not empty after trimming.
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

// parseUint parses a decimal unsigned integer and returns zero on failure.
func parseUint(value string) uint64 {
	parsed, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return 0
	}
	return parsed
}

// collapseSpaces trims value and replaces each whitespace run with one space.
func collapseSpaces(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func nativeEndianness() string {
	var value uint16 = 1
	if binary.NativeEndian.Uint16([]byte{byte(value), 0}) == 1 {
		return "little"
	}
	return "big"
}
