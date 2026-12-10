//go:build windows

package platform

import (
	"os"
)

func collectUserDirs() Dirs {
	home := firstNonEmpty(os.Getenv("USERPROFILE"), homeDirectory())
	appData := firstNonEmpty(absolutePath(os.Getenv("APPDATA")), childDir(home, "AppData/Roaming"))
	local := firstNonEmpty(absolutePath(os.Getenv("LOCALAPPDATA")), childDir(home, "AppData/Local"))
	return Dirs{
		Home: home, Config: appData, Data: appData, Cache: childDir(local, "Cache"),
		State: local, Runtime: absolutePath(os.Getenv("TEMP")),
		Desktop: childDir(home, "Desktop"), Documents: childDir(home, "Documents"),
		Downloads: childDir(home, "Downloads"), Music: childDir(home, "Music"),
		Pictures: childDir(home, "Pictures"), Videos: childDir(home, "Videos"),
	}
}
