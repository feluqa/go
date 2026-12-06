// Package components provides the small, framework-neutral pieces shared by
// Go-template components.
package components

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"strings"
	"sync/atomic"
)

//go:embed views/*.go.html
var library embed.FS

// AttributeBag is the caller-supplied HTML attributes for a component. It is
// an alias so it works directly with html/template view helpers such as merge.
type AttributeBag = map[string]any

// Data is the generic component context. Its fields are created from the
// component's props at the call site; applications do not declare a Go struct
// for every component.
type Data map[string]any

// Slot is trusted HTML rendered inside a component. Build it from templates,
// not from untrusted input.
type Slot = template.HTML

// FromAttributes turns component props and passthrough HTML attributes into
// the template context used by a .go.html component.
func FromAttributes(props, attrs AttributeBag, slot Slot) Data {
	data := make(Data, len(props)+2)
	for name, value := range props {
		data[name] = value
	}
	data["Attrs"] = attrs
	data["Slot"] = slot
	return data
}

// Bag turns alternating attribute names and values into an attribute bag.
func Bag(values ...any) (AttributeBag, error) {
	if len(values)%2 != 0 {
		return nil, fmt.Errorf("components: attribute pairs need a name and value")
	}
	bag := make(AttributeBag, len(values)/2)
	for index := 0; index < len(values); index += 2 {
		name, ok := values[index].(string)
		if !ok {
			return nil, fmt.Errorf("components: attribute name %d must be a string", index/2+1)
		}
		bag[name] = values[index+1]
	}
	return bag, nil
}

// Views exposes the reusable component templates for registration as a
// Laravel view namespace.
func Views() fs.FS {
	files, err := fs.Sub(library, "views")
	if err != nil {
		panic(err)
	}
	return files
}

var sequence atomic.Uint64

// ID creates a unique, readable component ID whose prefix is derived from
// value. The sequence keeps repeated components with the same value unique.
func ID(value any) string {
	seed := fmt.Sprint(value)
	sequence := sequence.Add(1)
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d", seed, sequence)))
	return fmt.Sprintf("cmp_%x", sum[:6])
}

// Trim removes surrounding whitespace from a value's string representation.
func Trim(value any) string { return strings.TrimSpace(fmt.Sprint(value)) }
