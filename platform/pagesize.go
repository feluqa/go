package platform

import "os"

// PageSize returns the host memory-page size in bytes. It uses the Go runtime
// value on all supported platforms and falls back to 4096 if unavailable.
func PageSize() int {
	if size := os.Getpagesize(); size > 0 {
		return size
	}
	return 4096
}
