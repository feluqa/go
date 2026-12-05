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

// Slot is trusted HTML rendered inside a component. Build it from templates,
// not from untrusted input.
type Slot = template.HTML

// StackProps are the typed inputs for the reusable stack component.
type StackProps struct {
	Gap   string
	Attrs AttributeBag
	Slot  Slot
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
