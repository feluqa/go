//go:build android

package platform

import "os"

func collectUserDirs() Dirs {
	home := homeDirectory()
	if home == "" {
		home = absolutePath(os.Getenv("TMPDIR"))
	}
	return Dirs{Home: home, Config: home, Data: home, Cache: home, State: home, Runtime: absolutePath(os.Getenv("TMPDIR"))}
}
