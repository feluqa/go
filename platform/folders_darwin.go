//go:build darwin && !ios

package platform

import (
	"os"
)

func collectUserDirs() Dirs {
	home := homeDirectory()
	library := childDir(home, "Library")
	return Dirs{
		Home:      home,
		Config:    childDir(library, "Preferences"),
		Data:      childDir(library, "Application Support"),
		Cache:     childDir(library, "Caches"),
		State:     childDir(library, "Application Support"),
		Runtime:   absolutePath(os.Getenv("TMPDIR")),
		Desktop:   childDir(home, "Desktop"),
		Documents: childDir(home, "Documents"),
		Downloads: childDir(home, "Downloads"),
		Music:     childDir(home, "Music"),
		Pictures:  childDir(home, "Pictures"),
		Videos:    childDir(home, "Movies"),
	}
}
