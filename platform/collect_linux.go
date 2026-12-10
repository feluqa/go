//go:build linux && !android

package platform

func collectSystem(info Info) Info { return collectLinuxSystem(info) }
func collectMachine() MachineInfo  { return collectLinuxMachine() }
func collectMemory() MemoryInfo    { return collectLinuxMemory() }
