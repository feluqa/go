//go:build !linux && !android && !windows && !darwin && !freebsd && !ios

package platform

import "os"

func collectSystem(info Info) Info {
	info.Hostname, _ = os.Hostname()
	info.DistributionFamily = info.OS
	return info
}

func collectMachine() MachineInfo { return MachineInfo{} }
func collectMemory() MemoryInfo   { return MemoryInfo{} }
