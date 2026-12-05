package catalog

import (
	"context"
	"testing"
)

func testService() Service {
	return Service{
		Types: map[string]Type{
			"service": {
				Key: "service",
				Fields: []Field{
					{Key: "summary", Kind: LongText, Translatable: true, Required: true},
					{Key: "featured", Kind: Boolean},
				},
			},
		},
		Store:         NewMemoryStore(),
		DefaultLocale: "en",
		Locales:       []string{"en", "fr"},
	}
}

func TestTypeValidationRejectsInvalidDefinitions(t *testing.T) {
	tests := []Type{
		{Key: "Bad Type"},
		{Key: "service", Fields: []Field{{Key: "slug", Kind: Text}}},
		{Key: "service", Fields: []Field{{Key: "state", Kind: Select}}},
	}
	for _, definition := range tests {
		if err := definition.Validate(); err == nil {
			t.Errorf("expected invalid definition to fail: %#v", definition)
		}
	}
}

func TestPublishRequiresDefaultLocaleAndLocksSlug(t *testing.T) {
	service := testService()
	entry, err := service.Create(context.Background(), Entry{
		Type: "service",
		Slug: "brand-core",
		Values: map[string]any{
			"featured": true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Publish(context.Background(), entry.ID, true); err == nil {
		t.Fatal("publishing without the required default translation should fail")
	}

	entry.Translations = map[string]map[string]any{"en": {"summary": "Brand strategy"}}
	entry, err = service.Update(context.Background(), entry)
	if err != nil {
		t.Fatal(err)
	}
	entry, err = service.Publish(context.Background(), entry.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	entry.Slug = "renamed-after-publication"
	if _, err := service.Update(context.Background(), entry); err == nil {
		t.Fatal("published slugs must remain immutable")
	}
}

func TestResolveUsesDefaultLanguageFallback(t *testing.T) {
	service := testService()
	entry := Entry{
		Type:         "service",
		Slug:         "brand-core",
		Status:       Published,
		Translations: map[string]map[string]any{"en": {"summary": "Brand strategy"}},
	}
	resolved := service.Resolve(entry, "fr")
	if !resolved.Fallback || resolved.Values["summary"] != "Brand strategy" {
		t.Fatalf("unexpected fallback entry: %#v", resolved)
	}
}

func TestMemoryStoreFiltersPublishedAndPaginates(t *testing.T) {
	store := NewMemoryStore()
	for _, entry := range []Entry{
		{Type: "service", Slug: "first", Status: Draft},
		{Type: "service", Slug: "second", Status: Published},
		{Type: "service", Slug: "third", Status: Published},
	} {
		if _, err := store.Create(context.Background(), entry); err != nil {
			t.Fatal(err)
		}
	}
	first, cursor, err := store.List(context.Background(), "service", "", 1, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 1 || first[0].Slug != "second" || cursor == "" {
		t.Fatalf("unexpected first page: %#v cursor %q", first, cursor)
	}
	second, next, err := store.List(context.Background(), "service", cursor, 1, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 1 || second[0].Slug != "third" || next != "" {
		t.Fatalf("unexpected second page: %#v cursor %q", second, next)
	}
}

func TestNewAPIKeyReturnsDigestOnly(t *testing.T) {
	plainText, digest, err := NewAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	if plainText == "" || digest == "" || plainText == digest {
		t.Fatalf("expected separate key and digest, got %q and %q", plainText, digest)
	}
}
