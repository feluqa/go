//go:build linux && !android

package platform

import "os"

func collectUserDirs() Dirs {
	return dirsFromXDG(homeDirectory(), os.Getenv)
}
