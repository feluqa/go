package layout

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestOverlayPrefersAppTemplateAndFallsBackToPackage(t *testing.T) {
	app := fstest.MapFS{"templates/site-layout.html": {Data: []byte("app layout")}}
	defaults := fstest.MapFS{
		"templates/site-layout.html":  {Data: []byte("package layout")},
		"templates/admin-layout.html": {Data: []byte("admin layout")},
	}
	files := Overlay(app, defaults)

	for name, want := range map[string]string{
		"templates/site-layout.html":  "app layout",
		"templates/admin-layout.html": "admin layout",
	} {
		data, err := fs.ReadFile(files, name)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != want {
			t.Errorf("%s = %q; want %q", name, data, want)
		}
	}
}

func TestConfigRejectsUnknownSlotsAndMissingTemplates(t *testing.T) {
	files := fstest.MapFS{"components/header.html": {Data: []byte("header")}}
	for _, config := range []Config{
		{Slots: map[string]string{"sidebar": "components/header"}},
		{Slots: map[string]string{"header": "components/missing"}},
		{Variants: map[string]string{"wide": "layouts/missing"}},
	} {
		if err := config.Validate(files); err == nil {
			t.Errorf("invalid layout config was accepted: %#v", config)
		}
	}
}

func TestVariantAndRouteNormalization(t *testing.T) {
	config := Config{Variants: map[string]string{"wide": "layouts/wide"}}
	if got := Variant(config, "wide"); got != "layouts/wide" {
		t.Fatalf("custom variant = %q", got)
	}
	if got := Variant(config, "landing"); got != "layouts/landing" {
		t.Fatalf("default variant = %q", got)
	}
	if got := NormalizeRoute("/services"); got != "/services/" {
		t.Fatalf("normalized route = %q", got)
	}
}
