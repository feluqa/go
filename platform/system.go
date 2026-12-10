// Package platform identifies the operating system and architecture running a
// Feluqa application. On Linux, it also reports distribution metadata from
// /etc/os-release.
package platform

import (
	"os"
	"runtime"
	"strconv"
	"strings"
)

const (
	OSLinux   = "linux"
	OSWindows = "windows"
	OSDarwin  = "darwin"

	FamilyDebian = "debian"
)

// Info describes the current runtime platform. OS and Architecture use Go's
// GOOS and GOARCH values. Linux distribution fields are empty when unavailable.
type Info struct {
	OS                  string
	Architecture        string
	Distribution        string
	DistributionFamily  string
	DistributionName    string
	DistributionVersion string
}

// Current returns platform information for the running Feluqa application.
// Cross-compiled applications report the target platform when they run.
func Current() Info {
	info := Info{OS: runtime.GOOS, Architecture: runtime.GOARCH}
	if info.OS != OSLinux {
		return info
	}
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return info
	}
	return parseOSRelease(info, data)
}

// IsOS reports whether the runtime OS matches name, ignoring case.
func (info Info) IsOS(name string) bool {
	return strings.EqualFold(info.OS, name)
}

// IsDistributionFamily reports whether the Linux distribution belongs to name.
func (info Info) IsDistributionFamily(name string) bool {
	return strings.EqualFold(info.DistributionFamily, name)
}

func parseOSRelease(info Info, data []byte) Info {
	values := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if ok {
			values[key] = unquote(value)
		}
	}
	info.Distribution = strings.ToLower(values["ID"])
	info.DistributionFamily = family(info.Distribution, strings.Fields(strings.ToLower(values["ID_LIKE"])))
	info.DistributionName = values["PRETTY_NAME"]
	if info.DistributionName == "" {
		info.DistributionName = values["NAME"]
	}
	info.DistributionVersion = values["VERSION_ID"]
	return info
}

func unquote(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "\"") {
		if decoded, err := strconv.Unquote(value); err == nil {
			return decoded
		}
	}
	return strings.Trim(value, "\"")
}

func family(id string, like []string) string {
	if result := knownFamily(id); result != "" {
		return result
	}
	for _, candidate := range like {
		if result := knownFamily(candidate); result != "" {
			return result
		}
	}
	if len(like) > 0 {
		return like[0]
	}
	return id
}

func knownFamily(distribution string) string {
	switch distribution {
	case "debian", "ubuntu", "linuxmint", "raspbian", "pop", "kali", "elementary", "zorin":
		return FamilyDebian
	default:
		return ""
	}
}
