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
	"strings"
	"sync"
	"time"
)

type Kind string

const (
	Text Kind = "text"
	LongText Kind = "long_text"
	Number Kind = "number"
	Boolean Kind = "boolean"
	Select Kind = "select"
	URL Kind = "url"
)

type Field struct {
	Key string `json:"key"`
	Kind Kind `json:"kind"`
	Translatable bool `json:"translatable,omitempty"`
	Required bool `json:"required,omitempty"`
	Options []string `json:"options,omitempty"`
}

type Type struct {
	Key string `json:"key"`
	Labels map[string]string `json:"labels"`
	Fields []Field `json:"fields"`
}

func (t Type) Validate() error {
	if !validKey(t.Key) { return fmt.Errorf("catalog: invalid type key %q", t.Key) }
	seen := map[string]bool{}
	for _, f := range t.Fields {
		if !validKey(f.Key) || seen[f.Key] { return fmt.Errorf("catalog: invalid or duplicate field %q in type %q", f.Key, t.Key) }
		seen[f.Key] = true
		switch f.Kind { case Text, LongText, Number, Boolean, Select, URL: default: return fmt.Errorf("catalog: field %q has invalid kind %q", f.Key, f.Kind) }
		if f.Kind == Select && len(f.Options) == 0 { return fmt.Errorf("catalog: select field %q has no options", f.Key) }
	}
	return nil
}

type Status string
const ( Draft Status = "draft"; Published Status = "published"; Archived Status = "archived" )

type Entry struct {
	ID int64 `json:"id"`
	Type string `json:"type"`
	Slug string `json:"slug"`
	Status Status `json:"status"`
	Position int `json:"position"`
	Values map[string]any `json:"values,omitempty"`
	Translations map[string]map[string]any `json:"translations,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
}

type ResolvedEntry struct {
	Entry
	Locale string `json:"locale"`
	AvailableLocales []string `json:"available_locales"`
	Fallback bool `json:"fallback"`
}

type Store interface {
	List(context.Context, string, string, int, string) ([]Entry, string, error)
	Get(context.Context, string, string) (Entry, error)
	Create(context.Context, Entry) (Entry, error)
	Update(context.Context, Entry) (Entry, error)
	Delete(context.Context, int64) error
	Publish(context.Context, int64, bool) (Entry, error)
}

type Service struct { Types map[string]Type; Store Store; DefaultLocale string; Locales []string }

func (s Service) ValidateTypes() error {
	seen := map[string]bool{}
	for key, typ := range s.Types { if key != typ.Key || seen[key] { return fmt.Errorf("catalog: type key mismatch or duplicate %q", key) }; seen[key] = true; if err := typ.Validate(); err != nil { return err } }
	return nil
}

func (s Service) ValidateEntry(entry Entry) error {
	typ, ok := s.Types[entry.Type]; if !ok { return fmt.Errorf("catalog: unknown type %q", entry.Type) }
	if !validKey(entry.Slug) { return fmt.Errorf("catalog: invalid slug %q", entry.Slug) }
	if entry.Status != Draft && entry.Status != Published && entry.Status != Archived { return fmt.Errorf("catalog: invalid status %q", entry.Status) }
	fields := map[string]Field{}; for _, f := range typ.Fields { fields[f.Key] = f }
	if err := validateValues(fields, entry.Values, false); err != nil { return err }
	for locale, values := range entry.Translations { if !contains(s.Locales, locale) { return fmt.Errorf("catalog: unsupported locale %q", locale) }; if err := validateValues(fields, values, true); err != nil { return fmt.Errorf("catalog: translation %s: %w", locale, err) } }
	if entry.Status == Published { if err := requiredValues(typ, entry, s.DefaultLocale); err != nil { return err } }
	return nil
}

func (s Service) Resolve(entry Entry, locale string) ResolvedEntry {
	values := map[string]any{}; for k,v := range entry.Values { values[k] = v }
	fallback := false
	if translated, ok := entry.Translations[locale]; ok { for k,v := range translated { values[k] = v } } else if locale != s.DefaultLocale { if translated, ok := entry.Translations[s.DefaultLocale]; ok { for k,v := range translated { values[k] = v }; fallback = true } }
	entry.Values = values
	locales := make([]string,0,len(entry.Translations)); for language := range entry.Translations { locales = append(locales, language) }; sort.Strings(locales)
	return ResolvedEntry{Entry:entry, Locale:locale, AvailableLocales:locales, Fallback:fallback}
}

func validateValues(fields map[string]Field, values map[string]any, translated bool) error {
	for key, value := range values { field, ok := fields[key]; if !ok { return fmt.Errorf("catalog: unknown field %q", key) }; if translated != field.Translatable { return fmt.Errorf("catalog: field %q belongs in %s values", key, map[bool]string{true:"translation",false:"base"}[field.Translatable]) }; if value == nil { continue }; switch field.Kind { case Text, LongText: if _,ok:=value.(string); !ok { return fmt.Errorf("catalog: field %q must be text",key) }; case Number: switch value.(type) { case float64,int,int64,json.Number: default: return fmt.Errorf("catalog: field %q must be numeric",key) }; case Boolean: if _,ok:=value.(bool); !ok { return fmt.Errorf("catalog: field %q must be boolean",key) }; case URL: raw,ok:=value.(string); if !ok { return fmt.Errorf("catalog: field %q must be a URL",key) }; parsed,err:=url.ParseRequestURI(raw); if err!=nil || parsed.Scheme=="" || parsed.Host=="" { return fmt.Errorf("catalog: field %q must be an absolute URL",key) }; case Select: raw,ok:=value.(string); if !ok || !contains(field.Options,raw) { return fmt.Errorf("catalog: field %q has invalid option",key) } } }
	return nil
}

func requiredValues(typ Type, entry Entry, locale string) error { translated := entry.Translations[locale]; for _,f := range typ.Fields { if !f.Required { continue }; values:=entry.Values; if f.Translatable { values=translated }; if values[f.Key]==nil || values[f.Key]=="" { return fmt.Errorf("catalog: required field %q is missing in %s",f.Key,locale) } }; return nil }
func validKey(value string) bool { if value=="" || strings.HasPrefix(value,"-") || strings.HasSuffix(value,"-") { return false }; for _,r:=range value { if !(r>='a'&&r<='z'||r>='0'&&r<='9'||r=='-'||r=='_') { return false } }; return true }
func contains(values []string, want string) bool { for _,v:=range values { if v==want { return true } }; return false }

var ErrNotFound = errors.New("catalog: entry not found")
var ErrConflict = errors.New("catalog: conflict")

// MemoryStore is the deterministic store used by tests and local examples.
type MemoryStore struct { mu sync.RWMutex; next int64; entries map[int64]Entry }
func NewMemoryStore() *MemoryStore { return &MemoryStore{next:1,entries:map[int64]Entry{}} }
func (m *MemoryStore) List(_ context.Context, kind, cursor string, limit int, since string) ([]Entry,string,error) { m.mu.RLock(); defer m.mu.RUnlock(); ids:=make([]int64,0); for id,e:=range m.entries { if (kind==""||e.Type==kind) && (cursor==""||fmt.Sprint(id)>cursor) && (since==""||e.UpdatedAt.Format(time.RFC3339Nano)>since) { ids=append(ids,id) } }; sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]}); if limit<1 {limit=25}; result:=[]Entry{}; for _,id:=range ids { result=append(result,clone(m.entries[id])); if len(result)==limit { break } }; next:=""; if len(ids)>len(result) { next=fmt.Sprint(result[len(result)-1].ID) }; return result,next,nil }
func (m *MemoryStore) Get(_ context.Context, kind, slug string) (Entry,error) { m.mu.RLock(); defer m.mu.RUnlock(); for _,e:=range m.entries { if e.Type==kind&&e.Slug==slug { return clone(e),nil } }; return Entry{},ErrNotFound }
func (m *MemoryStore) Create(_ context.Context,e Entry)(Entry,error){m.mu.Lock();defer m.mu.Unlock();for _,current:=range m.entries{if current.Type==e.Type&&current.Slug==e.Slug{return Entry{},ErrConflict}}; now:=time.Now().UTC();e.ID=m.next;m.next++;e.CreatedAt=now;e.UpdatedAt=now;m.entries[e.ID]=clone(e);return clone(e),nil}
func (m *MemoryStore) Update(_ context.Context,e Entry)(Entry,error){m.mu.Lock();defer m.mu.Unlock();old,ok:=m.entries[e.ID];if !ok{return Entry{},ErrNotFound};if old.Status==Published&&old.Slug!=e.Slug{return Entry{},fmt.Errorf("catalog: published slug is immutable")};for id,current:=range m.entries{if id!=e.ID&&current.Type==e.Type&&current.Slug==e.Slug{return Entry{},ErrConflict}};e.CreatedAt=old.CreatedAt;e.UpdatedAt=time.Now().UTC();e.PublishedAt=old.PublishedAt;m.entries[e.ID]=clone(e);return clone(e),nil}
func (m *MemoryStore) Delete(_ context.Context,id int64)error{m.mu.Lock();defer m.mu.Unlock();if _,ok:=m.entries[id];!ok{return ErrNotFound};delete(m.entries,id);return nil}
func (m *MemoryStore) Publish(_ context.Context,id int64,publish bool)(Entry,error){m.mu.Lock();defer m.mu.Unlock();e,ok:=m.entries[id];if !ok{return Entry{},ErrNotFound};if publish{now:=time.Now().UTC();e.Status=Published;e.PublishedAt=&now}else{e.Status=Draft;e.PublishedAt=nil};e.UpdatedAt=time.Now().UTC();m.entries[id]=clone(e);return clone(e),nil}
func clone(entry Entry)Entry{if entry.Values!=nil{b,_:=json.Marshal(entry.Values);_ = json.Unmarshal(b,&entry.Values)};if entry.Translations!=nil{b,_:=json.Marshal(entry.Translations);_ = json.Unmarshal(b,&entry.Translations)};return entry}
func NewAPIKey() (string,string,error){bytes:=make([]byte,32);if _,err:=rand.Read(bytes);err!=nil{return "","",err};plain:=hex.EncodeToString(bytes);sum:=sha256Sum(plain);return plain,sum,nil}
func sha256Sum(value string)string{sum:=sha256.Sum256([]byte(value));return hex.EncodeToString(sum[:])}
