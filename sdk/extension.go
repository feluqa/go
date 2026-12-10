package sdk

import (
	"fmt"
	"sync"

	laravel "go.laravel.com"
)

// Extension is a package that participates in Laravel for Go's package
// lifecycle. Implementations register their owned resources with Registrar.
type Extension interface {
	ID() string
	laravel.Package
}

var extensions = struct {
	sync.RWMutex
	byID map[string]Extension
	ids  []string
}{byID: make(map[string]Extension)}

// Register adds one explicitly imported extension to the host registry.
// Generated registries call this from their package initializer; extensions
// themselves must not use init functions for discovery.
func Register(extension Extension) error {
	if extension == nil || extension.ID() == "" {
		return fmt.Errorf("feluqa sdk: extension must have a non-empty ID")
	}
	key := extension.ID()
	extensions.Lock()
	defer extensions.Unlock()
	if _, exists := extensions.byID[key]; exists {
		return fmt.Errorf("feluqa sdk: duplicate extension ID %q", key)
	}
	extensions.byID[key] = extension
	extensions.ids = append(extensions.ids, key)
	return nil
}

// Extensions returns registered extensions in registration order.
func Extensions() []Extension {
	extensions.RLock()
	defer extensions.RUnlock()
	result := make([]Extension, 0, len(extensions.ids))
	for _, id := range extensions.ids {
		result = append(result, extensions.byID[id])
	}
	return result
}
