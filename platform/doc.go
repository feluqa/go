// Package platform inspects the system, hardware, memory, and standard user
// directories available to a Feluqa application.
//
// The package uses only the Go standard library. Its probes are best-effort:
// unavailable or restricted values remain empty or zero. It never reads or
// reports hardware serial numbers, UUIDs, machine IDs, or MAC addresses.
//
// The main entry points are Current, CurrentMachine, CurrentMemory, and
// UserDirs. Portable parsers are available internally across build targets so
// their behavior can be unit tested on any host operating system.
//
//	info := platform.Current()
//	machine := platform.CurrentMachine()
//	memory := platform.CurrentMemory()
//	appDirs, err := platform.UserDirs().ForApp("feluqa")
package platform
