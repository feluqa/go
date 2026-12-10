//go:build linux || android

package platform

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func collectLinuxSystem(info Info) Info {
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		distribution := parseOSRelease(data)
		info.Distribution = distribution.Distribution
		info.DistributionFamily = distribution.DistributionFamily
		info.DistributionName = distribution.DistributionName
		info.DistributionVersion = distribution.DistributionVersion
	}
	info.KernelRelease = readTrimmed("/proc/sys/kernel/osrelease")
	info.KernelVersion = firstLine(readTrimmed("/proc/version"))
	info.Hostname, _ = os.Hostname()
	if data, err := os.ReadFile("/proc/uptime"); err == nil {
		info.Uptime = parseUptime(data)
	}
	info.Container = detectContainer()
	info.Virtualization = detectLinuxVirtualization()
	return info
}

func readTrimmed(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func detectContainer() string {
	if os.Getenv("container") != "" {
		return strings.ToLower(strings.TrimSpace(os.Getenv("container")))
	}
	for _, marker := range []struct{ path, name string }{
		{"/.dockerenv", "docker"}, {"/run/.containerenv", "podman"},
	} {
		if _, err := os.Stat(marker.path); err == nil {
			return marker.name
		}
	}
	cgroup := strings.ToLower(readTrimmed("/proc/1/cgroup"))
	for _, name := range []string{"docker", "containerd", "podman", "kubepods", "lxc", "libpod"} {
		if strings.Contains(cgroup, name) {
			return name
		}
	}
	return ""
}

func detectLinuxVirtualization() string {
	text := strings.ToLower(strings.Join([]string{
		readTrimmed("/sys/class/dmi/id/sys_vendor"),
		readTrimmed("/sys/class/dmi/id/product_name"),
	}, " "))
	for _, match := range []struct{ needle, name string }{
		{"kvm", "kvm"}, {"qemu", "qemu"}, {"vmware", "vmware"},
		{"virtualbox", "virtualbox"}, {"innotek", "virtualbox"},
		{"xen", "xen"}, {"microsoft corporation", "hyper-v"},
		{"parallels", "parallels"}, {"amazon ec2", "amazon"},
		{"google", "google-cloud"}, {"bochs", "bochs"},
	} {
		if strings.Contains(text, match.needle) {
			return match.name
		}
	}
	for _, flag := range parseCPUInfo(readTrimmed("/proc/cpuinfo")).Flags {
		if flag == "hypervisor" {
			return "hypervisor"
		}
	}
	return ""
}

func collectLinuxMachine() MachineInfo {
	var machine MachineInfo
	read := func(name string) string { return readTrimmed(filepath.Join("/sys/class/dmi/id", name)) }
	machine.Manufacturer = read("sys_vendor")
	machine.ProductName = read("product_name")
	machine.ProductModel = machine.ProductName
	machine.ProductVersion = read("product_version")
	machine.BoardVendor = read("board_vendor")
	machine.BoardName = read("board_name")
	machine.Firmware = FirmwareInfo{Vendor: read("bios_vendor"), Version: read("bios_version"), Date: read("bios_date")}
	if _, err := os.Stat("/sys/firmware/efi"); err == nil {
		machine.BootMode = BootModeUEFI
		machine.SecureBoot = readSecureBoot()
	} else if machine.Manufacturer != "" || machine.ProductName != "" {
		machine.BootMode = BootModeLegacy
	}
	machine.TPM = readLinuxTPM()
	machine.CPU = parseCPUInfo(readTrimmed("/proc/cpuinfo"))
	machine.Storage = readLinuxBlockDevices()
	machine.Displays = readLinuxDisplays()
	machine.Batteries = readLinuxBatteries()
	machine.Chassis, machine.FormFactor = readLinuxChassis(read("chassis_type"))
	return machine
}

func readSecureBoot() string {
	paths, _ := filepath.Glob("/sys/firmware/efi/efivars/SecureBoot-*")
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil || len(data) < 5 {
			continue
		}
		if data[4] == 1 {
			return "enabled"
		}
		if data[4] == 0 {
			return "disabled"
		}
	}
	return ""
}

func readLinuxTPM() TPMInfo {
	paths, _ := filepath.Glob("/sys/class/tpm/tpm[0-9]*")
	if len(paths) == 0 {
		return TPMInfo{}
	}
	return TPMInfo{Present: true, Version: firstNonEmpty(
		readTrimmed(filepath.Join(paths[0], "tpm_version_major")),
		readTrimmed(filepath.Join(paths[0], "device", "description")),
	)}
}

func readLinuxBlockDevices() []BlockDevice {
	paths, _ := filepath.Glob("/sys/block/*")
	devices := make([]BlockDevice, 0, len(paths))
	for _, path := range paths {
		name := filepath.Base(path)
		if strings.HasPrefix(name, "loop") || strings.HasPrefix(name, "ram") || strings.HasPrefix(name, "zram") || strings.HasPrefix(name, "fd") {
			continue
		}
		devices = append(devices, parseSysfsBlockDevice(
			name,
			readTrimmed(filepath.Join(path, "device", "model")),
			readTrimmed(filepath.Join(path, "device", "vendor")),
			readTrimmed(filepath.Join(path, "size")),
			readTrimmed(filepath.Join(path, "removable")),
			readTrimmed(filepath.Join(path, "queue", "rotational")),
		))
	}
	return devices
}

func readLinuxDisplays() []DisplayController {
	paths, _ := filepath.Glob("/sys/bus/pci/devices/*")
	var displays []DisplayController
	for _, path := range paths {
		class := readTrimmed(filepath.Join(path, "class"))
		if !strings.HasPrefix(class, "0x03") {
			continue
		}
		vendor := strings.ToLower(readTrimmed(filepath.Join(path, "vendor")))
		displays = append(displays, DisplayController{
			Name: linuxGPUVendor(vendor), Vendor: vendor,
		})
	}
	return displays
}

func linuxGPUVendor(id string) string {
	switch id {
	case "0x10de":
		return "NVIDIA"
	case "0x1002":
		return "AMD"
	case "0x8086":
		return "Intel"
	case "0x1af4":
		return "Virtio"
	default:
		return ""
	}
}

func readLinuxBatteries() []BatteryInfo {
	paths, _ := filepath.Glob("/sys/class/power_supply/*")
	var batteries []BatteryInfo
	for _, path := range paths {
		if readTrimmed(filepath.Join(path, "type")) != "Battery" {
			continue
		}
		batteries = append(batteries, parseSysfsBattery(
			filepath.Base(path), readTrimmed(filepath.Join(path, "capacity")),
			readTrimmed(filepath.Join(path, "status")), readTrimmed(filepath.Join(path, "energy_full")),
		))
	}
	return batteries
}

func readLinuxChassis(value string) (string, string) {
	code, err := strconv.Atoi(value)
	if err != nil {
		return "", ""
	}
	switch code {
	case 3, 4, 5, 6, 7:
		return "desktop", "desktop"
	case 8, 9, 10, 14:
		return "portable", "laptop"
	case 11:
		return "handheld", "handheld"
	case 30, 31, 32:
		return "tablet", "tablet"
	case 23:
		return "server", "rack"
	default:
		return "", ""
	}
}

func collectLinuxMemory() MemoryInfo {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return MemoryInfo{}
	}
	return parseMemInfo(data)
}
