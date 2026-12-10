//go:build ios

package platform

import "os"

func collectSystem(info Info) Info {
	info.DistributionName = "iOS"
	info.DistributionFamily = FamilyIOS
	info.Hostname, _ = os.Hostname()
	return info
}

func collectMachine() MachineInfo { return MachineInfo{} }
func collectMemory() MemoryInfo   { return MemoryInfo{} }
