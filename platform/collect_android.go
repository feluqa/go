//go:build android

package platform

import "strings"

func collectSystem(info Info) Info {
	info = collectLinuxSystem(info)
	info.OS = OSAndroid
	info.DistributionFamily = FamilyAndroid
	info.DistributionName = "Android"
	info.DistributionVersion = androidProperty("ro.build.version.release")
	return info
}

func collectMachine() MachineInfo {
	machine := collectLinuxMachine()
	machine.Manufacturer = firstNonEmpty(androidProperty("ro.product.manufacturer"), machine.Manufacturer)
	machine.ProductName = firstNonEmpty(androidProperty("ro.product.name"), machine.ProductName)
	machine.ProductModel = firstNonEmpty(androidProperty("ro.product.model"), machine.ProductModel)
	machine.ProductVersion = firstNonEmpty(androidProperty("ro.build.version.release"), machine.ProductVersion)
	return machine
}

func collectMemory() MemoryInfo { return collectLinuxMemory() }

func androidProperty(name string) string {
	return strings.TrimSpace(probeOutput("getprop", name))
}
