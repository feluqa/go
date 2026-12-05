package layout

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

var Slots = []string{"head", "banner", "header", "nav", "page_before", "page_after", "footer", "scripts"}
var Variants = []string{"page", "landing", "minimal"}

type Tokens struct{ Brand, Logo, Color, DarkColor, Radius, Font, Spacing string }
type Config struct {
	Slots    map[string]string
	Variants map[string]string
	Tokens   Tokens
}

func (c Config) Validate(files fs.FS) error {
	for slot, name := range c.Slots {
		if !slices.Contains(Slots, slot) {
			return fmt.Errorf("layout: unknown slot %q", slot)
		}
		if !validTemplate(files, name) {
			return fmt.Errorf("layout: slot %q references missing template %q", slot, name)
		}
	}
	for variant, name := range c.Variants {
		if variant == "" || !validTemplate(files, name) {
			return fmt.Errorf("layout: variant %q references missing template %q", variant, name)
		}
	}
	return nil
}

func Overlay(app, defaults fs.FS) fs.FS { return overlay{app: app, defaults: defaults} }

type overlay struct{ app, defaults fs.FS }

func (o overlay) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	if o.app != nil {
		if file, err := o.app.Open(name); err == nil {
			return file, nil
		}
	}
	return o.defaults.Open(name)
}

func Dict(values ...any) (map[string]any, error) {
	if len(values)%2 != 0 {
		return nil, fmt.Errorf("layout: dict requires key/value pairs")
	}
	result := make(map[string]any, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, fmt.Errorf("layout: dict key %d is not a string", i/2)
		}
		result[key] = values[i+1]
	}
	return result, nil
}

func Variant(config Config, name string) string {
	if value := config.Variants[name]; value != "" {
		return value
	}
	if slices.Contains(Variants, name) {
		return path.Join("layouts", name)
	}
	return ""
}
func NormalizeRoute(route string) string {
	route = "/" + strings.Trim(route, "/")
	if route != "/" {
		route += "/"
	}
	return route
}
func validTemplate(files fs.FS, name string) bool {
	if name == "" || !fs.ValidPath(name) {
		return false
	}
	_, err := fs.Stat(files, name+".html")
	if err == nil {
		return true
	}
	_, err = fs.Stat(files, name)
	return err == nil
}
