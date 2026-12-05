// Package simplesite contains framework-neutral behavior shared by a simple site.
package simplesite

import (
	"errors"

	"feluqa/content"
)

// LocaleRoute is the POST endpoint used by the public language selector.
const LocaleRoute = "/locale"

// LocaleChange is the small form submitted by the language selector.
type LocaleChange struct {
	Page   string `json:"page"`
	Locale string `json:"locale"`
}

// LocaleDestination returns the indexed route for a page and supported locale.
func LocaleDestination(index *content.Index, change LocaleChange) (string, error) {
	if index == nil {
		return "", errors.New("simplesite: content index is unavailable")
	}
	if change.Page == "" || change.Locale == "" {
		return "", errors.New("simplesite: page and locale are required")
	}
	if route, ok := index.LocalizedRoute(change.Page, change.Locale); ok {
		return route, nil
	}
	return "", errors.New("simplesite: page or locale is not available")
}
