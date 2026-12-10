//go:build darwin && !ios

package platform

import (
	"os"
	"strconv"
	"strings"
	"time"
)

func collectSystem(info Info) Info {
	info.DistributionFamily = FamilyMacOS
	info.DistributionName = strings.TrimSpace(probeOutput("sw_vers", "-productName"))
	info.DistributionVersion = strings.TrimSpace(probeOutput("sw_vers", "-productVersion"))
	info.KernelRelease = sysctlValue("kern.osrelease")
	info.KernelVersion = sysctlValue("kern.osversion")
	info.Hostname, _ = os.Hostname()
	info.Uptime = parseBootTime(sysctlValue("kern.boottime"), time.Now())
	return info
}

func collectMachine() MachineInfo {
	model := sysctlValue("hw.model")
	cores := parsePositiveInt(sysctlValue("hw.physicalcpu"))
	threads := parsePositiveInt(sysctlValue("hw.logicalcpu"))
	if threads == 0 {
		threads = parsePositiveInt(sysctlValue("hw.ncpu"))
	}
	flags := strings.Fields(sysctlValue("machdep.cpu.features"))
	return MachineInfo{
		Manufacturer: "Apple", ProductName: model, ProductModel: model,
		CPU: CPUInfo{
			Vendor: firstNonEmpty(sysctlValue("machdep.cpu.vendor"), "Apple"),
			Model:  firstNonEmpty(sysctlValue("machdep.cpu.brand_string"), model),
			Cores:  cores, Threads: threads, Flags: flags,
		},
		Batteries: parseDarwinBatteries(probeOutput("pmset", "-g", "batt")),
	}
}

func collectMemory() MemoryInfo {
	pageSize := uint64(PageSize())
	physical := parseUint(sysctlValue("hw.memsize"))
	vm := probeOutput("vm_stat")
	freePages, inactivePages, speculativePages := parseVMStat(vm)
	available := (freePages + inactivePages + speculativePages) * pageSize
	free := freePages * pageSize
	totalSwap, freeSwap := parseSwapUsage(sysctlValue("vm.swapusage"))
	return MemoryInfo{Total: physical, Available: available, Free: free, SwapTotal: totalSwap, SwapFree: freeSwap}
}

func sysctlValue(name string) string {
	return strings.TrimSpace(probeOutput("sysctl", "-n", name))
}

func parsePositiveInt(value string) int {
	parsed, _ := strconv.Atoi(strings.TrimSpace(value))
	if parsed < 0 {
		return 0
	}
	return parsed
}

func parseDarwinBatteries(value string) []BatteryInfo {
	value = strings.ToLower(value)
	percent := 0
	for _, word := range strings.Fields(value) {
		if strings.HasSuffix(word, "%") {
			percent, _ = strconv.Atoi(strings.TrimSuffix(word, "%"))
		}
	}
	if percent == 0 && !strings.Contains(value, "battery") {
		return nil
	}
	state := ""
	if strings.Contains(value, "charging") {
		state = "charging"
	} else if strings.Contains(value, "discharging") {
		state = "discharging"
	} else if strings.Contains(value, "charged") {
		state = "full"
	}
	return []BatteryInfo{{Name: "internal", Percent: percent, State: state}}
}
