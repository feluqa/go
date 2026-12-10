package auth

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/schedule"
)

// Provider returns the Laravel package that registers auth-owned migrations.
func Provider() laravel.Package { return provider{} }

type provider struct{}

func (provider) Register(app *laravel.Registrar) error {
	app.Migrations(Migrations()...)
	app.Schedule(func(ctx context.Context, s *schedule.Schedule) {
		s.Call("auth:cleanup-challenges", func(ctx context.Context) error {
			return (SQLChallengeStore{}).Cleanup(ctx, time.Now())
		}).EveryFifteenMinutes()
	})
	return nil
}
