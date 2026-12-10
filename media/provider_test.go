package media

import (
	"testing"

	laravel "go.laravel.com"
)

func TestProviderRegistersMediaMigrations(t *testing.T) {
	migrations, err := laravel.Migrations(laravel.Options{Packages: []laravel.Package{Provider()}})
	if err != nil {
		t.Fatal(err)
	}
	if len(migrations) != 2 {
		t.Fatalf("registered migrations = %#v", migrations)
	}
	if migrations[0].Name != "2026_01_01_000001_create_feluqa_media_tables" || migrations[1].Name != "2026_12_04_000001_add_source_key_to_feluqa_media" {
		t.Fatalf("registered migration names = %q, %q", migrations[0].Name, migrations[1].Name)
	}
}
