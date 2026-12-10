//go:build !linux && !android && !windows && !darwin && !freebsd && !ios

package platform

func collectUserDirs() Dirs {
	home := homeDirectory()
	return Dirs{
		Home: home, Config: childDir(home, ".config"),
		Data:  childDir(home, ".local/share"),
		Cache: childDir(home, ".cache"), State: childDir(home, ".local/state"),
	}
}
