// Package admin provides framework-neutral helpers for catalog administration.
package admin

import (
	"context"
	"fmt"
	"strconv"

	"feluqa/catalog"
)

// Access lets a host connect its authentication system to the admin routes.
type Access interface {
	CanManageCatalog(context.Context) bool
}

// AccessFunc adapts a host authorization check to Access.
type AccessFunc func(context.Context) bool

func (check AccessFunc) CanManageCatalog(ctx context.Context) bool {
	return check(ctx)
}

// Audit records changes made through the admin workflow.
type Audit interface {
	Record(context.Context, string, catalog.Entry)
}

// AuditFunc adapts a function to Audit.
type AuditFunc func(context.Context, string, catalog.Entry)

func (record AuditFunc) Record(ctx context.Context, action string, entry catalog.Entry) {
	record(ctx, action, entry)
}

// Input contains the fields submitted by the generated entry form.
type Input struct {
	Slug         string                       `json:"slug"`
	Position     int                          `json:"position"`
	Values       map[string]string            `json:"values"`
	Translations map[string]map[string]string `json:"translations"`
}

// Entry builds a draft entry using the declared fields and supported locales.
func (f Input) Entry(typ catalog.Type, locales []string) (catalog.Entry, error) {
	entry := catalog.Entry{
		Type: typ.Key, Slug: f.Slug, Position: f.Position,
		Status: catalog.Draft, Values: map[string]any{},
		Translations: map[string]map[string]any{},
	}
	for _, locale := range locales {
		entry.Translations[locale] = map[string]any{}
	}
	for _, field := range typ.Fields {
		if field.Translatable {
			for _, locale := range locales {
				value := f.Translations[locale][field.Key]
				if value != "" {
					entry.Translations[locale][field.Key] = value
				}
			}
			continue
		}
		value, exists := f.Values[field.Key]
		if !exists {
			continue
		}
		converted, err := parseField(field, value)
		if err != nil {
			return catalog.Entry{}, fmt.Errorf("%s: %w", field.Key, err)
		}
		entry.Values[field.Key] = converted
	}
	return entry, nil
}

func parseField(field catalog.Field, value string) (any, error) {
	switch field.Kind {
	case catalog.Number:
		return strconv.ParseFloat(value, 64)
	case catalog.Boolean:
		return strconv.ParseBool(value)
	case catalog.Text, catalog.LongText, catalog.Select, catalog.URL:
		return value, nil
	default:
		return nil, fmt.Errorf("unsupported field kind %q", field.Kind)
	}
}
