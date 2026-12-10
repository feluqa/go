package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Dirs contains standard user directories. Values are absolute when the host
// provides an absolute home or XDG path; unavailable locations are empty.
type Dirs struct {
	Home      string // User home directory.
	Config    string // Configuration files.
	Data      string // Persistent application data.
	Cache     string // Re-creatable cache data.
	State     string // Persistent runtime state and logs.
	Runtime   string // Per-session runtime files, when available.
	Desktop   string // Desktop folder.
	Documents string // Documents folder.
	Downloads string // Downloads folder.
	Music     string // Music folder.
	Pictures  string // Pictures folder.
	Videos    string // Videos folder.
}

// AppDirs contains per-application locations derived from Dirs.
type AppDirs struct {
	Config  string // Per-app configuration directory.
	Data    string // Per-app persistent data directory.
	Cache   string // Per-app cache directory.
	State   string // Per-app state directory.
	Runtime string // Per-app runtime directory.
	Logs    string // Per-app logs directory.
}

var errInvalidAppName = errors.New("platform: app name must be a simple path component")

// UserDirs returns the standard user directories for the current platform.
// The function does not create directories or change permissions.
func UserDirs() Dirs { return collectUserDirs() }

// ForApp returns per-application directories below the corresponding user
// locations. appName must be a single portable path component; this prevents
// traversal outside the standard directories. No directories are created.
func (dirs Dirs) ForApp(appName string) (AppDirs, error) {
	if !validAppName(appName) {
		return AppDirs{}, errInvalidAppName
	}
	return AppDirs{
		Config:  childDir(dirs.Config, appName),
		Data:    childDir(dirs.Data, appName),
		Cache:   childDir(dirs.Cache, appName),
		State:   childDir(dirs.State, appName),
		Runtime: childDir(dirs.Runtime, appName),
		Logs:    childDir(dirs.State, filepath.Join(appName, "logs")),
	}, nil
}

func childDir(base, child string) string {
	if base == "" {
		return ""
	}
	return filepath.Join(base, child)
}

func absolutePath(path string) string {
	if !filepath.IsAbs(path) {
		return ""
	}
	return filepath.Clean(path)
}

func validAppName(name string) bool {
	if name == "" || name == "." || name == ".." || strings.TrimSpace(name) != name {
		return false
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}

func homeDirectory() string {
	if home := os.Getenv("HOME"); filepath.IsAbs(home) {
		return filepath.Clean(home)
	}
	home, _ := os.UserHomeDir()
	if filepath.IsAbs(home) {
		return filepath.Clean(home)
	}
	return ""
}

func dirsFromXDG(home string, getenv func(string) string) Dirs {
	config := xdgPath(getenv("XDG_CONFIG_HOME"), filepath.Join(home, ".config"))
	data := xdgPath(getenv("XDG_DATA_HOME"), filepath.Join(home, ".local", "share"))
	cache := xdgPath(getenv("XDG_CACHE_HOME"), filepath.Join(home, ".cache"))
	state := xdgPath(getenv("XDG_STATE_HOME"), filepath.Join(home, ".local", "state"))
	runtimeDir := getenv("XDG_RUNTIME_DIR")
	if !filepath.IsAbs(runtimeDir) {
		runtimeDir = ""
	}
	return Dirs{
		Home: home, Config: config, Data: data, Cache: cache, State: state,
		Runtime: runtimeDir,
		Desktop: childDir(home, "Desktop"), Documents: childDir(home, "Documents"),
		Downloads: childDir(home, "Downloads"), Music: childDir(home, "Music"),
		Pictures: childDir(home, "Pictures"), Videos: childDir(home, "Videos"),
	}
}

func xdgPath(value, fallback string) string {
	if filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	if filepath.IsAbs(fallback) {
		return filepath.Clean(fallback)
	}
	return ""
}
