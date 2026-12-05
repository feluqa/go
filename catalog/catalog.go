// Package catalog defines Feluqa's typed, translatable content catalog.
package catalog

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Kind describes the value type expected for a catalog field.
type Kind string

const (
	Text     Kind = "text"
	LongText Kind = "long_text"
	Number   Kind = "number"
	Boolean  Kind = "boolean"
	Select   Kind = "select"
	URL      Kind = "url"
)

// Field declares one validated value on a catalog type.
type Field struct {
	Key          string   `json:"key"`
	Kind         Kind     `json:"kind"`
	Translatable bool     `json:"translatable,omitempty"`
	Required     bool     `json:"required,omitempty"`
	Options      []string `json:"options,omitempty"`
}

// Type is a reusable schema for a family of catalog entries.
type Type struct {
	Key    string            `json:"key"`
	Labels map[string]string `json:"labels"`
	Fields []Field           `json:"fields"`
}

// Validate rejects invalid field definitions before the application serves requests.
func (t Type) Validate() error {
	if !validKey(t.Key) {
		return fmt.Errorf("catalog: invalid type key %q", t.Key)
	}

	seen := make(map[string]bool, len(t.Fields))
	for _, field := range t.Fields {
		if !validKey(field.Key) || reservedField(field.Key) || seen[field.Key] {
			return fmt.Errorf("catalog: invalid, reserved, or duplicate field %q in type %q", field.Key, t.Key)
		}
		seen[field.Key] = true
		switch field.Kind {
		case Text, LongText, Number, Boolean, Select, URL:
		default:
			return fmt.Errorf("catalog: field %q has invalid kind %q", field.Key, field.Kind)
		}
		if field.Kind == Select && len(field.Options) == 0 {
			return fmt.Errorf("catalog: select field %q has no options", field.Key)
		}
	}
	return nil
}

// Status controls whether an entry is editable, public, or hidden from normal lists.
type Status string

const (
	Draft     Status = "draft"
	Published Status = "published"
	Archived  Status = "archived"
)

// Entry is a catalog record with base values and locale-specific values.
type Entry struct {
	ID           int64                     `json:"id"`
	Type         string                    `json:"type"`
	Slug         string                    `json:"slug"`
	Status       Status                    `json:"status"`
	Position     int                       `json:"position"`
	Values       map[string]any            `json:"values,omitempty"`
	Translations map[string]map[string]any `json:"translations,omitempty"`
	CreatedAt    time.Time                 `json:"created_at"`
	UpdatedAt    time.Time                 `json:"updated_at"`
	PublishedAt  *time.Time                `json:"published_at,omitempty"`
}

// ResolvedEntry adds the language selected for an API consumer.
type ResolvedEntry struct {
	Entry
	Locale           string   `json:"locale"`
	AvailableLocales []string `json:"available_locales"`
	Fallback         bool     `json:"fallback"`
}

// Store is the persistence boundary implemented by a host application.
type Store interface {
	List(context.Context, string, string, int, string, bool) ([]Entry, string, error)
	Get(context.Context, string, string) (Entry, error)
	GetByID(context.Context, int64) (Entry, error)
	Create(context.Context, Entry) (Entry, error)
	Update(context.Context, Entry) (Entry, error)
	Delete(context.Context, int64) error
	Publish(context.Context, int64, bool) (Entry, error)
}

// Service validates writes and resolves values before the host persists or serves them.
type Service struct {
	Types         map[string]Type
	Store         Store
	DefaultLocale string
	Locales       []string
}

// ValidateTypes checks that each registered type has a matching key and valid fields.
func (s Service) ValidateTypes() error {
	for key, typ := range s.Types {
		if key != typ.Key {
			return fmt.Errorf("catalog: type map key %q does not match type key %q", key, typ.Key)
		}
		if err := typ.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// ValidateEntry validates base values, translations, and publish completeness.
func (s Service) ValidateEntry(entry Entry) error {
	typ, ok := s.Types[entry.Type]
	if !ok {
		return fmt.Errorf("catalog: unknown type %q", entry.Type)
	}
	if !validKey(entry.Slug) {
		return fmt.Errorf("catalog: invalid slug %q", entry.Slug)
	}
	if entry.Status != Draft && entry.Status != Published && entry.Status != Archived {
		return fmt.Errorf("catalog: invalid status %q", entry.Status)
	}

	fields := make(map[string]Field, len(typ.Fields))
	for _, field := range typ.Fields {
		fields[field.Key] = field
	}
	if err := validateValues(fields, entry.Values, false); err != nil {
		return err
	}
	for locale, values := range entry.Translations {
		if !contains(s.Locales, locale) {
			return fmt.Errorf("catalog: unsupported locale %q", locale)
		}
		if err := validateValues(fields, values, true); err != nil {
			return fmt.Errorf("catalog: translation %s: %w", locale, err)
		}
	}
	if entry.Status == Published {
		if err := requiredValues(typ, entry, s.DefaultLocale); err != nil {
			return err
		}
	}
	return nil
}

// Create validates and stores a new entry.
func (s Service) Create(ctx context.Context, entry Entry) (Entry, error) {
	if entry.Status == "" {
		entry.Status = Draft
	}
	if err := s.ValidateEntry(entry); err != nil {
		return Entry{}, err
	}
	return s.Store.Create(ctx, entry)
}

// Update validates a complete replacement entry before storing it.
func (s Service) Update(ctx context.Context, entry Entry) (Entry, error) {
	if err := s.ValidateEntry(entry); err != nil {
		return Entry{}, err
	}
	return s.Store.Update(ctx, entry)
}

// Publish checks required default-language values before changing status.
func (s Service) Publish(ctx context.Context, id int64, publish bool) (Entry, error) {
	entry, err := s.Store.GetByID(ctx, id)
	if err != nil {
		return Entry{}, err
	}
	if publish {
		entry.Status = Published
	} else {
		entry.Status = Draft
	}
	if err := s.ValidateEntry(entry); err != nil {
		return Entry{}, err
	}
	return s.Store.Publish(ctx, id, publish)
}

// Resolve overlays the requested translation, then the default-language fallback.
func (s Service) Resolve(entry Entry, locale string) ResolvedEntry {
	values := make(map[string]any, len(entry.Values))
	for key, value := range entry.Values {
		values[key] = value
	}
	fallback := false
	if translated, ok := entry.Translations[locale]; ok {
		for key, value := range translated {
			values[key] = value
		}
	} else if locale != s.DefaultLocale {
		if translated, ok := entry.Translations[s.DefaultLocale]; ok {
			for key, value := range translated {
				values[key] = value
			}
			fallback = true
		}
	}
	entry.Values = values

	locales := make([]string, 0, len(entry.Translations))
	for language := range entry.Translations {
		locales = append(locales, language)
	}
	sort.Strings(locales)
	return ResolvedEntry{Entry: entry, Locale: locale, AvailableLocales: locales, Fallback: fallback}
}

func validateValues(fields map[string]Field, values map[string]any, translated bool) error {
	for key, value := range values {
		field, ok := fields[key]
		if !ok {
			return fmt.Errorf("catalog: unknown field %q", key)
		}
		if translated != field.Translatable {
			return fmt.Errorf("catalog: field %q is in the wrong value set", key)
		}
		if value == nil {
			continue
		}
		if err := validateFieldValue(field, value); err != nil {
			return err
		}
	}
	return nil
}

func validateFieldValue(field Field, value any) error {
	invalid := func() error {
		return fmt.Errorf("catalog: field %q has an invalid value for %s", field.Key, field.Kind)
	}
	switch field.Kind {
	case Text, LongText:
		if _, ok := value.(string); !ok {
			return invalid()
		}
	case Number:
		switch value.(type) {
		case float64, int, int64, json.Number:
		default:
			return invalid()
		}
	case Boolean:
		if _, ok := value.(bool); !ok {
			return invalid()
		}
	case URL:
		text, ok := value.(string)
		parsed, err := url.ParseRequestURI(text)
		if !ok || err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return invalid()
		}
	case Select:
		text, ok := value.(string)
		if !ok || !contains(field.Options, text) {
			return invalid()
		}
	}
	return nil
}

func requiredValues(typ Type, entry Entry, locale string) error {
	translations := entry.Translations[locale]
	for _, field := range typ.Fields {
		if !field.Required {
			continue
		}
		values := entry.Values
		if field.Translatable {
			values = translations
		}
		if values[field.Key] == nil || values[field.Key] == "" {
			return fmt.Errorf("catalog: required field %q is missing in %s", field.Key, locale)
		}
	}
	return nil
}

func validKey(value string) bool {
	if value == "" || strings.HasPrefix(value, "-") || strings.HasSuffix(value, "-") {
		return false
	}
	for _, char := range value {
		if !(char >= 'a' && char <= 'z' || char >= '0' && char <= '9' || char == '-' || char == '_') {
			return false
		}
	}
	return true
}

func reservedField(key string) bool {
	switch key {
	case "id", "type", "slug", "status", "position", "values", "translations", "created_at", "updated_at", "published_at":
		return true
	default:
		return false
	}
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

var ErrNotFound = errors.New("catalog: entry not found")
var ErrConflict = errors.New("catalog: conflict")

// MemoryStore is a concurrency-safe store used by tests and local examples.
type MemoryStore struct {
	mu      sync.RWMutex
	next    int64
	entries map[int64]Entry
}

// NewMemoryStore returns an empty in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{next: 1, entries: make(map[int64]Entry)}
}

// List returns deterministic pages, optionally limited to published entries.
func (m *MemoryStore) List(_ context.Context, kind, cursor string, limit int, since string, publishedOnly bool) ([]Entry, string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	cursorID, _ := strconv.ParseInt(cursor, 10, 64)
	ids := make([]int64, 0, len(m.entries))
	for id, entry := range m.entries {
		if kind != "" && entry.Type != kind {
			continue
		}
		if cursor != "" && id <= cursorID {
			continue
		}
		if since != "" && entry.UpdatedAt.Format(time.RFC3339Nano) <= since {
			continue
		}
		if publishedOnly && entry.Status != Published {
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	if limit < 1 {
		limit = 25
	}

	entries := make([]Entry, 0, limit)
	for _, id := range ids {
		if len(entries) == limit {
			break
		}
		entries = append(entries, cloneEntry(m.entries[id]))
	}
	nextCursor := ""
	if len(ids) > len(entries) {
		nextCursor = fmt.Sprint(entries[len(entries)-1].ID)
	}
	return entries, nextCursor, nil
}

// Get returns an entry by its type and slug.
func (m *MemoryStore) Get(_ context.Context, kind, slug string) (Entry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, entry := range m.entries {
		if entry.Type == kind && entry.Slug == slug {
			return cloneEntry(entry), nil
		}
	}
	return Entry{}, ErrNotFound
}

// GetByID returns an entry by its database identifier.
func (m *MemoryStore) GetByID(_ context.Context, id int64) (Entry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	entry, ok := m.entries[id]
	if !ok {
		return Entry{}, ErrNotFound
	}
	return cloneEntry(entry), nil
}

// Create stores a new draft entry and assigns its timestamps and identifier.
func (m *MemoryStore) Create(_ context.Context, entry Entry) (Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, current := range m.entries {
		if current.Type == entry.Type && current.Slug == entry.Slug {
			return Entry{}, ErrConflict
		}
	}
	now := time.Now().UTC()
	entry.ID = m.next
	m.next++
	entry.CreatedAt = now
	entry.UpdatedAt = now
	m.entries[entry.ID] = cloneEntry(entry)
	return cloneEntry(entry), nil
}

// Update replaces an entry while preserving its creation and publish timestamps.
func (m *MemoryStore) Update(_ context.Context, entry Entry) (Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	old, ok := m.entries[entry.ID]
	if !ok {
		return Entry{}, ErrNotFound
	}
	if old.Status == Published && old.Slug != entry.Slug {
		return Entry{}, errors.New("catalog: published slug is immutable")
	}
	for id, current := range m.entries {
		if id != entry.ID && current.Type == entry.Type && current.Slug == entry.Slug {
			return Entry{}, ErrConflict
		}
	}
	entry.CreatedAt = old.CreatedAt
	entry.UpdatedAt = time.Now().UTC()
	entry.PublishedAt = old.PublishedAt
	m.entries[entry.ID] = cloneEntry(entry)
	return cloneEntry(entry), nil
}

// Delete removes an entry by identifier.
func (m *MemoryStore) Delete(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.entries[id]; !ok {
		return ErrNotFound
	}
	delete(m.entries, id)
	return nil
}

// Publish changes an entry's public status; Service.Publish enforces completeness.
func (m *MemoryStore) Publish(_ context.Context, id int64, publish bool) (Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.entries[id]
	if !ok {
		return Entry{}, ErrNotFound
	}
	if publish {
		now := time.Now().UTC()
		entry.Status = Published
		entry.PublishedAt = &now
	} else {
		entry.Status = Draft
		entry.PublishedAt = nil
	}
	entry.UpdatedAt = time.Now().UTC()
	m.entries[id] = cloneEntry(entry)
	return cloneEntry(entry), nil
}

func cloneEntry(entry Entry) Entry {
	if entry.Values != nil {
		data, _ := json.Marshal(entry.Values)
		_ = json.Unmarshal(data, &entry.Values)
	}
	if entry.Translations != nil {
		data, _ := json.Marshal(entry.Translations)
		_ = json.Unmarshal(data, &entry.Translations)
	}
	return entry
}

// NewAPIKey generates a one-time API key and the SHA-256 digest to store.
func NewAPIKey() (plainText, digest string, err error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", "", err
	}
	plainText = hex.EncodeToString(secret)
	digestBytes := sha256.Sum256([]byte(plainText))
	return plainText, hex.EncodeToString(digestBytes[:]), nil
}
