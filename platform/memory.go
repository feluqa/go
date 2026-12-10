package platform

// MemoryInfo reports physical memory, swap, and page size in bytes.
// Free is immediately unused memory; Available includes memory that can be
// reclaimed by the operating system. Used is Total minus Available.
type MemoryInfo struct {
	Total     uint64
	Available uint64
	Free      uint64
	Used      uint64
	SwapTotal uint64
	SwapFree  uint64
	SwapUsed  uint64
	PageSize  uint64
}

// CurrentMemory returns best-effort memory statistics. Unsupported or
// restricted counters remain zero.
func CurrentMemory() MemoryInfo {
	info := collectMemory()
	info.PageSize = uint64(PageSize())
	if info.Available > info.Total {
		info.Available = info.Total
	}
	if info.Free > info.Total {
		info.Free = info.Total
	}
	if info.SwapFree > info.SwapTotal {
		info.SwapFree = info.SwapTotal
	}
	info.Used = subtract(info.Total, info.Available)
	info.SwapUsed = subtract(info.SwapTotal, info.SwapFree)
	return info
}

func subtract(total, free uint64) uint64 {
	if free >= total {
		return 0
	}
	return total - free
}
