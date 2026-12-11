package auth

import (
	authmigrations "feluqa.com/auth/database/migrations"
	"go.laravel.com/db"
)

// Migrations returns database migrations owned by the auth package.
func Migrations() []db.Migration { return authmigrations.All() }
