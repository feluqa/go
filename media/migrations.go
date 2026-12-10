package media

import (
	"go.feluqa.numerimondes.com/media/library"
	"go.laravel.com/db"
)

// Migrations returns the database schema owned by the media package.
func Migrations() []db.Migration {
	return []db.Migration{library.MediaMigration, library.KeyMigration}
}
