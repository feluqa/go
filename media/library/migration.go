package library

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

const (
	TableName        = "feluqa_media"
	FoldersTableName = "feluqa_media_folders"
	MaxKeyLength     = 191
	SourceKeyColumn  = "source_key"
)

// MediaMigration creates the media library's tables.
var MediaMigration = db.Migration{Name: "2026_01_01_000001_create_feluqa_media_tables", Run: createMediaTables}

// KeyMigration adds the source_key column used for idempotent imports.
var KeyMigration = db.Migration{Name: "2026_12_04_000001_add_source_key_to_feluqa_media", Run: addKeyColumn}

func createMediaTables(ctx context.Context) error {
	err := schema.Create(ctx, FoldersTableName, func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.ForeignID("parent_id").Nullable().References(FoldersTableName).NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, TableName, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("folder_id").Nullable().References(FoldersTableName).NullOnDelete()
		table.String("name")
		table.String("disk")
		table.String("path")
		table.String("mime").Length(100)
		table.BigInteger("size").Unsigned()
		table.Integer("width").Unsigned().Nullable()
		table.Integer("height").Unsigned().Nullable()
		table.JSON("sizes").Nullable()
		table.String("alt").Nullable()
		table.Text("description").Nullable()
		table.JSON("tags").Nullable()
		table.Timestamps()
	})
}

func addKeyColumn(ctx context.Context) error {
	exists, err := schema.HasColumn(ctx, TableName, SourceKeyColumn)
	if err != nil || exists {
		return err
	}
	return schema.Alter(ctx, TableName, func(table *schema.Blueprint) {
		table.String(SourceKeyColumn).Length(MaxKeyLength).Nullable().Unique()
	})
}
