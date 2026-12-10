package auth

import (
	"testing"

	laravel "go.laravel.com"
)

func TestProviderRegistersAuthMigrations(t *testing.T) {
	migrations, err := laravel.Migrations(laravel.Options{Packages: []laravel.Package{Provider()}})
	if err != nil {
		t.Fatal(err)
	}
	if len(migrations) != 1 || migrations[0].Name != "2026_12_09_000001_create_feluqa_auth_challenges" {
		t.Fatalf("registered migrations = %#v", migrations)
	}
}
