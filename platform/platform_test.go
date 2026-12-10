package platform

import (
	"bytes"
	"testing"
	"time"
)

func TestParseMemInfo(t *testing.T) {
	data := []byte("MemTotal: 1000 kB\nMemFree: 100 kB\nMemAvailable: 400 kB\nSwapTotal: 500 kB\nSwapFree: 300 kB\n")
	got := parseMemInfo(data)
	if got.Total != 1_024_000 || got.Available != 409_600 || got.Free != 102_400 {
		t.Fatalf("RAM values = %#v", got)
	}
	if got.SwapTotal != 512_000 || got.SwapFree != 307_200 {
		t.Fatalf("swap values = %#v", got)
	}
}

func TestParseMemInfoFallbackAndMalformedLines(t *testing.T) {
	data := []byte("MemTotal: 100 kB\nMemFree: 10 kB\nBuffers: 5 kB\nCached: 20 kB\nSReclaimable: 3 kB\nShmem: 2 kB\nbad line\n")
	got := parseMemInfo(data)
	if got.Available != 36*1024 {
		t.Fatalf("fallback available = %d; want %d", got.Available, 36*1024)
	}
}

func TestParseCPUInfo(t *testing.T) {
	data := `processor : 0
vendor_id : GenuineIntel
model name : Example CPU
physical id : 0
core id : 0
cpu cores : 2
cpu MHz : 2400.5
flags : fpu sse sse2

processor : 1
vendor_id : GenuineIntel
model name : Example CPU
physical id : 0
core id : 1
cpu cores : 2
flags : fpu sse sse2
`
	got := parseCPUInfo(data)
	if got.Vendor != "GenuineIntel" || got.Model != "Example CPU" || got.Threads != 2 || got.Cores != 2 {
		t.Fatalf("CPU values = %#v", got)
	}
	if got.FrequencyHz != 2_400_500_000 || len(got.Flags) != 3 {
		t.Fatalf("CPU frequency or flags = %#v", got)
	}
}

func TestParseDMIExcludesIdentifiers(t *testing.T) {
	data := []byte("sys_vendor: Example Corp\nproduct_name: Workstation\nproduct_serial: private-value\nboard_name: Mainboard\nboard_serial: private-value\n")
	got := parseDMI(data)
	if got["sys_vendor"] != "Example Corp" || got["product_name"] != "Workstation" || got["board_name"] != "Mainboard" {
		t.Fatalf("DMI values = %#v", got)
	}
	if _, ok := got["product_serial"]; ok {
		t.Fatal("DMI parser retained a product serial")
	}
	if _, ok := got["board_serial"]; ok {
		t.Fatal("DMI parser retained a board serial")
	}
}

func TestParseGetprop(t *testing.T) {
	got := parseGetprop([]byte("[ro.product.model]: [Example Phone]\n[ro.build.version.release]: [15]\n"))
	if got["ro.product.model"] != "Example Phone" || got["ro.build.version.release"] != "15" {
		t.Fatalf("getprop values = %#v", got)
	}
}

func TestParseSysctlAndSysfsValues(t *testing.T) {
	sysctl := parseSysctlFields("hw.memsize: 17179869184\nkern.osrelease: 24.1.0\n")
	if sysctl["hw.memsize"] != "17179869184" || sysctl["kern.osrelease"] != "24.1.0" {
		t.Fatalf("sysctl fields = %#v", sysctl)
	}
	device := parseSysfsBlockDevice("sda", "Example SSD", "Example Vendor", "2000000", "0", "0")
	if device.SizeBytes != 1_024_000_000 || device.Removable || device.Rotational {
		t.Fatalf("block device = %#v", device)
	}
	battery := parseSysfsBattery("BAT0", "87", "Charging", "52000000")
	if battery.Percent != 87 || battery.State != "charging" || battery.CapacityWh != 52 {
		t.Fatalf("battery = %#v", battery)
	}
}

func TestParseVMStatAndSwap(t *testing.T) {
	free, inactive, speculative := parseVMStat("Pages free: 10.\nPages inactive: 20.\nPages speculative: 3.\n")
	if free != 10 || inactive != 20 || speculative != 3 {
		t.Fatalf("VM pages = %d/%d/%d", free, inactive, speculative)
	}
	total, free := parseSwapUsage("total = 1.00G used = 256.00M free = 768.00M")
	if total != 1<<30 || free != 768<<20 {
		t.Fatalf("swap bytes = %d/%d", total, free)
	}
	if got := parseByteQuantity("1.50K"); got != 1536 {
		t.Fatalf("parseByteQuantity = %d", got)
	}
}

func TestParseFreeBSDSwap(t *testing.T) {
	input := "Device 1K-blocks Used Avail Capacity\n/dev/ada0p3 1048576 262144 786432 25%\nTotal 1048576 262144 786432 25%\n"
	total, free := parseFreeBSDSwap(input)
	if total != 1<<30 || free != 768<<20 {
		t.Fatalf("FreeBSD swap = %d/%d", total, free)
	}
}

func TestPortableWindowsJSONAndBootTimeParsing(t *testing.T) {
	items := parseJSONObjects([]byte(`[{"Name":"Disk A"},{"Name":"Disk B"}]`))
	if len(items) != 2 || items[1]["Name"] != "Disk B" {
		t.Fatalf("JSON array = %#v", items)
	}
	single := parseJSONObjects([]byte(`{"Name":"Disk A"}`))
	if len(single) != 1 || single[0]["Name"] != "Disk A" {
		t.Fatalf("JSON object = %#v", single)
	}
	if got := parseJSONObjects([]byte("not json")); got != nil {
		t.Fatalf("invalid JSON = %#v", got)
	}
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	if got := parseTimestampUptime("2026-12-10T11:00:00Z", now); got != time.Hour {
		t.Fatalf("timestamp uptime = %s", got)
	}
}

func TestLimitedBuffer(t *testing.T) {
	buffer := &limitedBuffer{limit: 4}
	if n, err := buffer.Write([]byte("abcdef")); err != nil || n != 6 {
		t.Fatalf("Write = %d, %v", n, err)
	}
	if !bytes.Equal(buffer.buffer.Bytes(), []byte("abcd")) || !buffer.truncated {
		t.Fatalf("bounded output = %q, truncated=%t", buffer.buffer.Bytes(), buffer.truncated)
	}
}
