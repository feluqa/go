//go:build windows

package platform

import (
	"strconv"
	"strings"
	"time"
)

func collectSystem(info Info) Info {
	info.DistributionFamily = FamilyWindows
	data := powershellObject(`$o=Get-CimInstance Win32_OperatingSystem; [PSCustomObject]@{Caption=$o.Caption;Version=$o.Version;Build=$o.BuildNumber;Boot=$o.LastBootUpTime} | ConvertTo-Json -Compress`)
	info.DistributionName = jsonString(data["Caption"])
	info.DistributionVersion = jsonString(data["Version"])
	info.KernelRelease = firstNonEmpty(jsonString(data["Build"]), info.DistributionVersion)
	info.KernelVersion = info.DistributionName
	info.Hostname = strings.TrimSpace(probeOutput("hostname"))
	if boot, ok := data["Boot"].(string); ok {
		info.Uptime = parseTimestampUptime(boot, time.Now())
	}
	return info
}

func collectMachine() MachineInfo {
	data := powershellObject(`$c=Get-CimInstance Win32_ComputerSystem; $b=Get-CimInstance Win32_BIOS; $p=Get-CimInstance Win32_BaseBoard; $cpu=Get-CimInstance Win32_Processor | Select-Object -First 1; [PSCustomObject]@{Manufacturer=$c.Manufacturer;Model=$c.Model;ProductName=$c.SystemFamily;ProductVersion=$c.SystemSKUNumber;BoardVendor=$p.Manufacturer;BoardName=$p.Product;FirmwareVendor=$b.Manufacturer;FirmwareVersion=$b.SMBIOSBIOSVersion;FirmwareDate=$b.ReleaseDate;CPUVendor=$cpu.Manufacturer;CPUModel=$cpu.Name;Cores=$cpu.NumberOfCores;Threads=$cpu.NumberOfLogicalProcessors;FrequencyMHz=$cpu.MaxClockSpeed} | ConvertTo-Json -Compress`)
	machine := MachineInfo{
		Manufacturer: jsonString(data["Manufacturer"]), ProductName: jsonString(data["ProductName"]),
		ProductModel: jsonString(data["Model"]), ProductVersion: jsonString(data["ProductVersion"]),
		BoardVendor: jsonString(data["BoardVendor"]), BoardName: jsonString(data["BoardName"]),
		Firmware: FirmwareInfo{Vendor: jsonString(data["FirmwareVendor"]), Version: jsonString(data["FirmwareVersion"]), Date: jsonString(data["FirmwareDate"])},
		CPU: CPUInfo{
			Vendor: jsonString(data["CPUVendor"]), Model: jsonString(data["CPUModel"]),
			Cores: jsonInt(data["Cores"]), Threads: jsonInt(data["Threads"]),
			FrequencyHz: uint64(jsonInt(data["FrequencyMHz"])) * 1_000_000,
		},
	}
	if boot := strings.TrimSpace(probeOutput("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "try { if (Confirm-SecureBootUEFI) { 'enabled' } else { 'disabled' } } catch { '' }")); boot != "" {
		machine.BootMode = BootModeUEFI
		machine.SecureBoot = strings.ToLower(boot)
	}
	tpm := powershellObject(`$t=Get-Tpm; [PSCustomObject]@{Present=$t.TpmPresent;Ready=$t.TpmReady;Version=$t.ManufacturerVersion} | ConvertTo-Json -Compress`)
	machine.TPM = TPMInfo{Present: jsonBool(tpm["Present"]), Version: jsonString(tpm["Version"])}
	for _, item := range powershellList(`Get-CimInstance Win32_DiskDrive | Select-Object Model,Manufacturer,Size,MediaType | ConvertTo-Json -Compress -Depth 3`) {
		machine.Storage = append(machine.Storage, BlockDevice{
			Name: jsonString(item["MediaType"]), Model: jsonString(item["Model"]),
			Vendor: jsonString(item["Manufacturer"]), SizeBytes: jsonUint(item["Size"]),
		})
	}
	for _, item := range powershellList(`Get-CimInstance Win32_VideoController | Select-Object Name,AdapterCompatibility | ConvertTo-Json -Compress -Depth 3`) {
		machine.Displays = append(machine.Displays, DisplayController{Name: jsonString(item["Name"]), Vendor: jsonString(item["AdapterCompatibility"])})
	}
	for _, item := range powershellList(`Get-CimInstance Win32_Battery | Select-Object Name,EstimatedChargeRemaining,BatteryStatus,DesignCapacity | ConvertTo-Json -Compress -Depth 3`) {
		machine.Batteries = append(machine.Batteries, BatteryInfo{Name: jsonString(item["Name"]), Percent: jsonInt(item["EstimatedChargeRemaining"]), State: jsonString(item["BatteryStatus"])})
	}
	return machine
}

func collectMemory() MemoryInfo {
	data := powershellObject(`$o=Get-CimInstance Win32_OperatingSystem; [PSCustomObject]@{Total=$o.TotalVisibleMemorySize*1KB;Free=$o.FreePhysicalMemory*1KB;VirtualTotal=$o.TotalVirtualMemorySize*1KB;VirtualFree=$o.FreeVirtualMemory*1KB} | ConvertTo-Json -Compress`)
	total := jsonUint(data["Total"])
	free := jsonUint(data["Free"])
	virtualTotal := jsonUint(data["VirtualTotal"])
	virtualFree := jsonUint(data["VirtualFree"])
	return MemoryInfo{Total: total, Available: free, Free: free, SwapTotal: subtract(virtualTotal, total), SwapFree: subtract(virtualFree, free)}
}

func powershellObject(script string) map[string]any {
	return probeJSON("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
}

func powershellList(script string) []map[string]any {
	output := probeOutput("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	return parseJSONObjects([]byte(output))
}

func jsonString(value any) string {
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text)
	}
	return ""
}

func jsonInt(value any) int {
	switch number := value.(type) {
	case float64:
		return int(number)
	case string:
		parsed, _ := strconv.Atoi(number)
		return parsed
	default:
		return 0
	}
}

func jsonUint(value any) uint64 {
	switch number := value.(type) {
	case float64:
		if number > 0 {
			return uint64(number)
		}
	case string:
		return parseUint(number)
	}
	return 0
}

func jsonBool(value any) bool {
	if result, ok := value.(bool); ok {
		return result
	}
	return false
}
