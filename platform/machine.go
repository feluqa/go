package platform

// Boot-mode names used by MachineInfo.BootMode.
const (
	BootModeUEFI   = "uefi"
	BootModeLegacy = "legacy-bios"
)

// MachineInfo contains privacy-preserving hardware and firmware details.
// Empty fields and nil slices mean that a value was unavailable or restricted.
// Serial numbers, UUIDs, machine IDs, and MAC addresses are never collected.
type MachineInfo struct {
	Manufacturer   string              // System manufacturer, when available.
	ProductName    string              // Product family name.
	ProductModel   string              // Product model name.
	ProductVersion string              // Non-unique product version text.
	BoardVendor    string              // Motherboard or board manufacturer.
	BoardName      string              // Motherboard or board product name.
	Firmware       FirmwareInfo        // BIOS or firmware metadata.
	BootMode       string              // BootModeUEFI, BootModeLegacy, or empty if unknown.
	SecureBoot     string              // "enabled", "disabled", or empty if unknown.
	TPM            TPMInfo             // Trusted Platform Module status.
	CPU            CPUInfo             // Processor details without unique identifiers.
	Storage        []BlockDevice       // Descriptive storage properties only.
	Displays       []DisplayController // Display controllers visible to the OS.
	Batteries      []BatteryInfo       // Batteries visible to the OS.
	Chassis        string              // Chassis category, when reported by firmware.
	FormFactor     string              // Broad form factor such as laptop or desktop.
}

// FirmwareInfo describes BIOS or firmware without exposing unique IDs.
type FirmwareInfo struct {
	Vendor  string // Firmware publisher.
	Version string // Firmware version string.
	Date    string // Firmware release date string.
}

// TPMInfo reports TPM presence and version when the host exposes them.
type TPMInfo struct {
	Present bool   // Whether a TPM device is visible.
	Version string // TPM version or non-unique device description.
}

// CPUInfo describes processor properties that do not uniquely identify a
// machine. Flags contains instruction-set and capability names only.
type CPUInfo struct {
	Vendor      string   // Processor vendor name.
	Model       string   // Processor model description.
	Cores       int      // Physical cores when available.
	Threads     int      // Logical processors when available.
	Flags       []string // CPU capability names, never per-machine identifiers.
	FrequencyHz uint64   // Reported maximum or current frequency in hertz.
}

// BlockDevice contains non-unique, descriptive properties of a storage device.
type BlockDevice struct {
	Name       string // Kernel-visible device name.
	Model      string // Device model description.
	Vendor     string // Device vendor description.
	SizeBytes  uint64 // Approximate capacity in bytes.
	Removable  bool   // Whether the OS marks the device removable.
	Rotational bool   // Whether the device uses rotational media.
}

// DisplayController describes a display or graphics controller.
type DisplayController struct {
	Name   string // Controller name or driver description.
	Vendor string // Vendor name when available.
}

// BatteryInfo contains charge and state information, when available.
type BatteryInfo struct {
	Name       string  // OS-visible battery name.
	Percent    int     // Reported charge percentage, from 0 through 100.
	State      string  // OS-reported charging state.
	CapacityWh float64 // Full design capacity in watt-hours.
}

// CurrentMachine returns best-effort hardware and firmware information.
// Collection does not fail when permissions or platform APIs restrict access.
func CurrentMachine() MachineInfo { return collectMachine() }
