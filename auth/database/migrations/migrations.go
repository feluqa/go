package migrations

import (
	"go.laravel.com/db"
)

// All returns migrations owned by the auth package.
func All() []db.Migration {
	return []db.Migration{createChallengeMigration()}
}
