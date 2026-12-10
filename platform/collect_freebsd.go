//go:build freebsd

package platform

import (
	"os"
	"strings"
	"time"
)

func collectSystem(info Info) Info {
	info.DistributionFamily = FamilyFreeBSD
	info.KernelRelease = strings.TrimSpace(probeOutput("uname", "-r"))
	info.KernelVersion = firstLine(probeOutput("uname", "-v"))
	info.Hostname, _ = os.Hostname()
	info.Uptime = parseBootTime(sysctlValue("kern.boottime"), time.Now())
	info.DistributionName = "FreeBSD"
	info.DistributionVersion = info.KernelRelease
	info.DistributionFamily = FamilyFreeBSD
	return info
}

func collectMachine() MachineInfo {
	return MachineInfo{
		Manufacturer: strings.TrimSpace(probeOutput("kenv", "smbios.system.maker")),
		ProductName:  strings.TrimSpace(probeOutput("kenv", "smbios.system.product")),
		ProductModel: sysctlValue("hw.model"),
		BoardVendor:  strings.TrimSpace(probeOutput("kenv", "smbios.planar.maker")),
		BoardName:    strings.TrimSpace(probeOutput("kenv", "smbios.planar.product")),
		Firmware: FirmwareInfo{
			Vendor:  strings.TrimSpace(probeOutput("kenv", "smbios.bios.vendor")),
			Version: strings.TrimSpace(probeOutput("kenv", "smbios.bios.version")),
		},
		CPU: CPUInfo{
			Model: sysctlValue("hw.model"), Cores: parsePositiveInt(sysctlValue("hw.ncpu")),
			Threads: parsePositiveInt(sysctlValue("hw.ncpu")),
		},
	}
}

func collectMemory() MemoryInfo {
	total := parseUint(sysctlValue("hw.physmem"))
	pageSize := uint64(PageSize())
	freePages := parseUint(sysctlValue("vm.stats.vm.v_free_count"))
	inactivePages := parseUint(sysctlValue("vm.stats.vm.v_inactive_count"))
	cachePages := parseUint(sysctlValue("vm.stats.vm.v_cache_count"))
	available := (freePages + inactivePages + cachePages) * pageSize
	totalSwap, freeSwap := parseFreeBSDSwap(probeOutput("swapinfo", "-k"))
	return MemoryInfo{Total: total, Available: available, Free: freePages * pageSize, SwapTotal: totalSwap, SwapFree: freeSwap}
}

func sysctlValue(name string) string {
	return strings.TrimSpace(probeOutput("sysctl", "-n", name))
}

func parsePositiveInt(value string) int {
	return int(parseUint(value))
}
