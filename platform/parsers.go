package platform

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// parseOSRelease parses the portable key/value format used by Linux
// distributions. Only release metadata is returned; machine identifiers are
// never read or stored.
func parseOSRelease(data []byte) Info {
	values := parseAssignments(data)
	distribution := strings.ToLower(values["ID"])
	likes := strings.Fields(strings.ToLower(values["ID_LIKE"]))
	return Info{
		Distribution:        distribution,
		DistributionFamily:  distributionFamily(distribution, likes),
		DistributionName:    firstNonEmpty(values["PRETTY_NAME"], values["NAME"]),
		DistributionVersion: values["VERSION_ID"],
	}
}

func parseAssignments(data []byte) map[string]string {
	allowed := map[string]bool{
		"ID": true, "ID_LIKE": true, "NAME": true, "PRETTY_NAME": true,
		"VERSION": true, "VERSION_ID": true, "VERSION_CODENAME": true,
		"BUILD_ID": true,
	}
	values := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if ok && allowed[key] {
			values[key] = unquote(value)
		}
	}
	return values
}

func unquote(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		if decoded, err := strconv.Unquote(value); err == nil {
			return decoded
		}
	}
	if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
		return value[1 : len(value)-1]
	}
	return value
}

func distributionFamily(id string, like []string) string {
	if family := knownDistributionFamily(id); family != "" {
		return family
	}
	for _, candidate := range like {
		if family := knownDistributionFamily(candidate); family != "" {
			return family
		}
	}
	if len(like) > 0 {
		return like[0]
	}
	return id
}

func knownDistributionFamily(id string) string {
	switch id {
	case "debian", "ubuntu", "linuxmint", "raspbian", "pop", "kali", "elementary", "zorin", "deepin", "tuxedo":
		return FamilyDebian
	case "rhel", "centos", "rocky", "almalinux", "ol", "oracle", "redhat", "scientific":
		return FamilyRHEL
	case "fedora":
		return FamilyFedora
	case "arch", "manjaro", "endeavouros", "garuda", "artix":
		return FamilyArch
	case "opensuse", "opensuse-leap", "opensuse-tumbleweed", "sles", "sled":
		return FamilySUSE
	case "alpine":
		return FamilyAlpine
	case "gentoo", "funtoo":
		return FamilyGentoo
	case "nixos":
		return FamilyNixOS
	case "void":
		return FamilyVoid
	case "slackware":
		return FamilySlackware
	default:
		return ""
	}
}

func parseUptime(data []byte) time.Duration {
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || seconds < 0 || seconds > float64((1<<63-1)/int64(time.Second)) {
		return 0
	}
	return time.Duration(seconds * float64(time.Second))
}

// parseMemInfo parses Linux /proc/meminfo values and normalizes them to bytes.
func parseMemInfo(data []byte) MemoryInfo {
	values := make(map[string]uint64)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		key, raw, ok := strings.Cut(scanner.Text(), ":")
		if !ok {
			continue
		}
		fields := strings.Fields(raw)
		if len(fields) == 0 {
			continue
		}
		amount := parseUint(fields[0])
		if len(fields) > 1 && strings.EqualFold(fields[1], "kb") {
			amount *= 1024
		}
		values[strings.TrimSpace(key)] = amount
	}
	total, free := values["MemTotal"], values["MemFree"]
	available := values["MemAvailable"]
	if available == 0 {
		available = free + values["Buffers"] + values["Cached"] + values["SReclaimable"]
		available = subtract(available, values["Shmem"])
	}
	return MemoryInfo{Total: total, Available: available, Free: free, SwapTotal: values["SwapTotal"], SwapFree: values["SwapFree"]}
}

// parseCPUInfo parses /proc/cpuinfo without retaining per-core identifiers.
func parseCPUInfo(value string) CPUInfo {
	var cpu CPUInfo
	blocks := strings.Split(strings.TrimSpace(value), "\n\n")
	seenCores := make(map[string]struct{})
	for _, block := range blocks {
		fields := parseCPUFields([]byte(block))
		if len(fields) == 0 {
			continue
		}
		cpu.Threads++
		cpu.Vendor = firstNonEmpty(cpu.Vendor, fields["vendor_id"], fields["CPU implementer"])
		cpu.Model = firstNonEmpty(cpu.Model, fields["model name"], fields["Hardware"], fields["Processor"])
		if flags := firstNonEmpty(fields["flags"], fields["Features"]); flags != "" && len(cpu.Flags) == 0 {
			cpu.Flags = strings.Fields(flags)
		}
		if core := fields["core id"]; core != "" {
			seenCores[fields["physical id"]+":"+core] = struct{}{}
		}
		if cpu.FrequencyHz == 0 {
			if mhz, err := strconv.ParseFloat(fields["cpu MHz"], 64); err == nil && mhz > 0 {
				cpu.FrequencyHz = uint64(mhz * 1_000_000)
			}
		}
		if cpu.Cores == 0 {
			cpu.Cores = int(parseUint(fields["cpu cores"]))
		}
	}
	if len(seenCores) > cpu.Cores {
		cpu.Cores = len(seenCores)
	}
	if cpu.Cores == 0 {
		cpu.Cores = cpu.Threads
	}
	return cpu
}

func parseCPUFields(data []byte) map[string]string {
	allowed := map[string]bool{
		"processor": true, "vendor_id": true, "CPU implementer": true,
		"model name": true, "Hardware": true, "Processor": true,
		"flags": true, "Features": true, "core id": true,
		"physical id": true, "cpu cores": true, "cpu MHz": true,
	}
	result := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), ":")
		key = strings.TrimSpace(key)
		if ok && allowed[key] {
			result[key] = strings.TrimSpace(value)
		}
	}
	return result
}

// parseDMI parses descriptive DMI fields while explicitly discarding
// identifiers that could identify an individual device.
func parseDMI(data []byte) map[string]string {
	allowed := map[string]bool{
		"sys_vendor": true, "product_name": true, "product_version": true,
		"board_vendor": true, "board_name": true, "bios_vendor": true,
		"bios_version": true, "bios_date": true, "chassis_type": true,
	}
	result := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), ":")
		key = strings.TrimSpace(key)
		if ok && allowed[key] {
			result[key] = strings.TrimSpace(value)
		}
	}
	return result
}

func parseSysctlFields(data string) map[string]string {
	allowed := map[string]bool{
		"hw.memsize": true, "hw.pagesize": true, "hw.ncpu": true,
		"hw.physmem": true, "hw.model": true, "kern.osrelease": true,
		"kern.osversion": true, "kern.boottime": true,
		"vm.stats.vm.v_free_count": true, "vm.stats.vm.v_inactive_count": true,
		"vm.stats.vm.v_cache_count": true,
	}
	result := make(map[string]string)
	for _, line := range strings.Split(data, "\n") {
		key, value, ok := strings.Cut(line, ":")
		key = strings.TrimSpace(key)
		if ok && allowed[key] {
			result[key] = strings.TrimSpace(value)
		}
	}
	return result
}

func parseSysfsBlockDevice(name, model, vendor, sectors, removable, rotational string) BlockDevice {
	return BlockDevice{
		Name: name, Model: strings.TrimSpace(model), Vendor: strings.TrimSpace(vendor),
		SizeBytes:  parseUint(sectors) * 512,
		Removable:  strings.TrimSpace(removable) == "1",
		Rotational: strings.TrimSpace(rotational) == "1",
	}
}

func parseSysfsBattery(name, capacity, status, energyMicroWh string) BatteryInfo {
	percent, _ := strconv.Atoi(strings.TrimSpace(capacity))
	if percent < 0 || percent > 100 {
		percent = 0
	}
	return BatteryInfo{
		Name: name, Percent: percent, State: strings.ToLower(strings.TrimSpace(status)),
		CapacityWh: float64(parseUint(energyMicroWh)) / 1_000_000,
	}
}

func parseGetprop(data []byte) map[string]string {
	result := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		keyStart, keyEnd := strings.Index(line, "["), strings.Index(line, "]:")
		valueStart := strings.LastIndex(line, "[")
		valueEnd := strings.LastIndex(line, "]")
		if keyStart < 0 || keyEnd <= keyStart || valueStart < keyEnd || valueEnd < valueStart {
			continue
		}
		result[line[keyStart+1:keyEnd]] = line[valueStart+1 : valueEnd]
	}
	return result
}

func parseVMStat(value string) (free, inactive, speculative uint64) {
	for _, line := range strings.Split(value, "\n") {
		key, raw, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		pages := parseUint(strings.Trim(strings.TrimSpace(raw), "."))
		switch strings.ToLower(key) {
		case "pages free":
			free = pages
		case "pages inactive":
			inactive = pages
		case "pages speculative":
			speculative = pages
		}
	}
	return
}

func parseSwapUsage(value string) (total, free uint64) {
	fields := strings.Fields(strings.NewReplacer("=", " ", ",", " ").Replace(value))
	for index := 0; index+1 < len(fields); index++ {
		switch fields[index] {
		case "total":
			total = parseByteQuantity(fields[index+1])
		case "free":
			free = parseByteQuantity(fields[index+1])
		}
	}
	return
}

func parseByteQuantity(value string) uint64 {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	unit := strings.ToUpper(value[len(value)-1:])
	number := strings.TrimRight(value, "KMGTPkmg tp")
	amount, err := strconv.ParseFloat(number, 64)
	if err != nil || amount < 0 {
		return 0
	}
	if index := strings.Index("KMGTP", unit); index >= 0 {
		for range index + 1 {
			amount *= 1024
		}
	}
	return uint64(amount)
}

func parseFreeBSDSwap(value string) (total, free uint64) {
	lines := strings.Split(value, "\n")
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) < 4 || strings.EqualFold(fields[0], "total") {
			continue
		}
		total += parseUint(fields[1]) * 1024
		free += parseUint(fields[3]) * 1024
	}
	return
}

func parseBootTime(value string, now time.Time) time.Duration {
	fields := strings.FieldsFunc(value, func(r rune) bool { return r == '{' || r == '}' || r == ',' })
	for _, field := range fields {
		key, raw, ok := strings.Cut(field, "=")
		if ok && strings.TrimSpace(key) == "sec" {
			seconds := parseUint(raw)
			if seconds > 0 && seconds <= uint64(now.Unix()) {
				return now.Sub(time.Unix(int64(seconds), 0))
			}
		}
	}
	return 0
}

func parseTimestampUptime(value string, now time.Time) time.Duration {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.9999999", "20060102150405.000000-0700"} {
		if started, err := time.Parse(layout, strings.TrimSpace(value)); err == nil && !started.After(now) {
			return now.Sub(started)
		}
	}
	return 0
}

func parseJSONObjects(data []byte) []map[string]any {
	var list []map[string]any
	if json.Unmarshal(data, &list) == nil {
		return list
	}
	var single map[string]any
	if json.Unmarshal(data, &single) == nil && single != nil {
		return []map[string]any{single}
	}
	return nil
}
