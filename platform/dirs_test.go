package platform

import (
	"path/filepath"
	"testing"
)

func TestDirsFromXDG(t *testing.T) {
	root := t.TempDir()
	values := map[string]string{
		"XDG_CONFIG_HOME": filepath.Join(root, "config"), "XDG_DATA_HOME": filepath.Join(root, "data"),
		"XDG_CACHE_HOME": filepath.Join(root, "cache"), "XDG_STATE_HOME": filepath.Join(root, "state"),
		"XDG_RUNTIME_DIR": filepath.Join(root, "runtime"),
	}
	home := filepath.Join(root, "home", "user")
	got := dirsFromXDG(home, func(key string) string { return values[key] })
	if got.Config != values["XDG_CONFIG_HOME"] || got.Data != values["XDG_DATA_HOME"] || got.Cache != values["XDG_CACHE_HOME"] || got.State != values["XDG_STATE_HOME"] || got.Runtime != values["XDG_RUNTIME_DIR"] {
		t.Fatalf("XDG directories = %#v", got)
	}
	if got.Downloads != filepath.Join(home, "Downloads") {
		t.Fatalf("Downloads = %q", got.Downloads)
	}
}

func TestDirsFromXDGDefaultsAndRelativeOverrides(t *testing.T) {
	home := filepath.Join(t.TempDir(), "home", "user")
	got := dirsFromXDG(home, func(key string) string {
		if key == "XDG_CONFIG_HOME" {
			return "relative/config"
		}
		return ""
	})
	if got.Config != filepath.Join(home, ".config") || got.Data != filepath.Join(home, ".local", "share") || got.Cache != filepath.Join(home, ".cache") || got.State != filepath.Join(home, ".local", "state") {
		t.Fatalf("default directories = %#v", got)
	}
}

func TestForAppAndNameValidation(t *testing.T) {
	root := t.TempDir()
	dirs := Dirs{Config: filepath.Join(root, "cfg"), Data: filepath.Join(root, "data"), Cache: filepath.Join(root, "cache"), State: filepath.Join(root, "state"), Runtime: filepath.Join(root, "run")}
	got, err := dirs.ForApp("feluqa.desktop")
	if err != nil {
		t.Fatal(err)
	}
	if got.Config != filepath.Join(dirs.Config, "feluqa.desktop") || got.Logs != filepath.Join(dirs.State, "feluqa.desktop", "logs") {
		t.Fatalf("app directories = %#v", got)
	}
	for _, name := range []string{"", ".", "..", "../escape", `a\\b`, "/absolute", "with space"} {
		if _, err := dirs.ForApp(name); err == nil {
			t.Errorf("ForApp(%q) accepted an invalid name", name)
		}
	}
}

func TestForAppLeavesUnavailableRootsEmpty(t *testing.T) {
	got, err := (Dirs{}).ForApp("feluqa")
	if err != nil {
		t.Fatal(err)
	}
	if got.Config != "" || got.Data != "" || got.Cache != "" || got.State != "" || got.Runtime != "" || got.Logs != "" {
		t.Fatalf("unexpected relative paths: %#v", got)
	}
}

func TestPageSizeIsPositive(t *testing.T) {
	if PageSize() <= 0 {
		t.Fatalf("PageSize() = %d", PageSize())
	}
}
