package auth

import (
	"context"
	"errors"

	"go.feluqa.numerimondes.com/forms"
	lauth "go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/web"
)

// UserStore creates a user for a registration flow. Implementations should
// map only approved profile fields and persist passwordHash as password.
type UserStore[U lauth.Authenticatable] interface {
	Create(context.Context, forms.Data) (*U, error)
}

// RegisterWith builds the default registration adapter on Laravel's hasher
// and session login primitives.
func RegisterWith[U lauth.Authenticatable](store UserStore[U]) func(*web.Request, forms.Data) error {
	return registerWith(store, nil)
}

func registerWith[U lauth.Authenticatable](store UserStore[U], after func(*web.Request, *U) error) func(*web.Request, forms.Data) error {
	return func(r *web.Request, data forms.Data) error {
		if store == nil {
			return errors.New("auth: user store is required")
		}
		password := data.String("password")
		hashed, err := hash.From(r).Make(password)
		if err != nil {
			return err
		}
		attrs := forms.Data{}
		for key, value := range data {
			if key != "password" && key != "password_confirmation" {
				attrs[key] = value
			}
		}
		attrs["password"] = hashed
		user, err := store.Create(r, attrs)
		if err != nil {
			return err
		}
		if err := lauth.Login[U](r, user, false); err != nil {
			return err
		}
		if after != nil {
			return after(r, user)
		}
		return nil
	}
}

// LaravelResetLink returns an adapter using Laravel's cache-backed reset link
// broker. Unknown accounts are skipped with the same nil result as known ones.
func LaravelResetLink[U lauth.Authenticatable](send func(context.Context, *U, string) error) func(*web.Request, string) error {
	return func(r *web.Request, email string) error { return lauth.SendResetLinkWith[U](r, email, send) }
}

// LaravelResetPassword adapts Laravel's single-use, hashed reset token API.
func LaravelResetPassword[U lauth.Authenticatable](r *web.Request, email, token, password string) error {
	_, err := lauth.ResetPassword[U](r, email, token, password)
	return err
}

// LaravelVerifyEmail adapts Laravel's signed email-verification route.
func LaravelVerifyEmail[U lauth.MustVerifyEmail](r *web.Request) error {
	_, err := lauth.VerifyEmail[U](r)
	return err
}
