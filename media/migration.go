package media

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

const (
	MaxKeyLength    = 191
	SourceKeyColumn = "source_key"
)

// KeyMigration adds the source_key column used for idempotent imports.
var KeyMigration = db.Migration{Name: "2026_12_04_000001_add_source_key_to_feluqa_media", Run: addKeyColumn}

func addKeyColumn(ctx context.Context) error {
	exists, err := schema.HasColumn(ctx, TableName, SourceKeyColumn)
	if err != nil || exists {
		return err
	}
	return schema.Alter(ctx, TableName, func(table *schema.Blueprint) {
		table.String(SourceKeyColumn).Length(MaxKeyLength).Nullable().Unique()
	})
}
