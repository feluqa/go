package auth

import (
	"context"
	"testing"

	"go.feluqa.numerimondes.com/forms"
	"go.laravel.com"
	lauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type registrationStore struct{ data forms.Data }

func (s *registrationStore) Create(_ context.Context, data forms.Data) (*resetTestUser, error) {
	s.data = data
	return &resetTestUser{ID: "42", Email: data.String("email"), Password: data.String("password")}, nil
}

func TestRegisterWithHashesPasswordAndStartsSession(t *testing.T) {
	store := &registrationStore{}
	users := &resetTestUsers{user: resetTestUser{ID: "42", Email: "person@example.test"}}
	client := laraveltest.New(t, laravel.Options{
		Users:      []laravel.UserProvider{laravel.Users[resetTestUser](users)},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(lauth.Session[resetTestUser]{}) },
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/register-test", func(r *web.Request) *web.Response {
				err := RegisterWith[resetTestUser](store)(r, forms.Data{"email": "person@example.test", "password": "secure-password", "password_confirmation": "secure-password"})
				if err != nil {
					return web.Fail(err)
				}
				if !lauth.Check(r) {
					return web.Fail(errorsNoSession{})
				}
				return web.NoContent()
			})
		}},
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "BCRYPT_ROUNDS": "4"}))
	client.Get("/register-test").AssertNoContent()
	if store.data.String("password") == "secure-password" || !hash.Check("secure-password", store.data.String("password")) {
		t.Fatal("password was not securely hashed")
	}
	if _, ok := store.data["password_confirmation"]; ok {
		t.Fatal("password confirmation reached user store")
	}
}

type errorsNoSession struct{}

func (errorsNoSession) Error() string { return "registration did not authenticate user" }
