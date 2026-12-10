//go:build ios

package platform

import "os"

func collectUserDirs() Dirs {
	home := homeDirectory()
	if home == "" {
		home = absolutePath(os.Getenv("TMPDIR"))
	}
	library := childDir(home, "Library")
	return Dirs{
		Home:      home,
		Config:    childDir(library, "Preferences"),
		Data:      childDir(library, "Application Support"),
		Cache:     childDir(library, "Caches"),
		State:     childDir(library, "Application Support"),
		Runtime:   absolutePath(os.Getenv("TMPDIR")),
		Documents: childDir(home, "Documents"),
	}
}
