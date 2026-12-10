package auth

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type resetTestUser struct {
	ID       string
	Email    string
	Password string
	Remember string
}

func (u resetTestUser) AuthIdentifier() string    { return u.ID }
func (u resetTestUser) AuthPassword() string      { return u.Password }
func (u resetTestUser) AuthRememberToken() string { return u.Remember }

type resetTestUsers struct{ user resetTestUser }

func (s *resetTestUsers) Find(_ context.Context, id string) (*resetTestUser, error) {
	if id != s.user.ID {
		return nil, nil
	}
	user := s.user
	return &user, nil
}

func (s *resetTestUsers) FindForLogin(_ context.Context, login string) (*resetTestUser, error) {
	if login != s.user.Email {
		return nil, nil
	}
	user := s.user
	return &user, nil
}

func (s *resetTestUsers) UpdatePassword(_ context.Context, user *resetTestUser, password string) error {
	s.user.Password = password
	user.Password = password
	return nil
}

func (s *resetTestUsers) UpdateRememberToken(_ context.Context, user *resetTestUser, token string) error {
	s.user.Remember = token
	user.Remember = token
	return nil
}

func resetLaravelClient(t *testing.T, users *resetTestUsers, send func(context.Context, *resetTestUser, string) error, resetErr *error) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Users: []laravel.UserProvider{laravel.Users[resetTestUser](users)},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/password/reset/{token}", func(*web.Request) *web.Response { return web.NoContent() }).Name("password.reset")
			route.Get("/test/send-reset", func(r *web.Request) *web.Response {
				if err := LaravelResetLink[resetTestUser](send)(r, users.user.Email); err != nil {
					return web.Fail(err)
				}
				return web.NoContent()
			})
			route.Get("/test/reset", func(r *web.Request) *web.Response {
				*resetErr = LaravelResetPassword[resetTestUser](r, r.URL.Query().Get("email"), r.URL.Query().Get("token"), "correct horse battery staple")
				return web.NoContent()
			})
		}},
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory"}))
}

func TestLaravelResetTokenIsNotStoredAndCanOnlyBeUsedOnce(t *testing.T) {
	users := &resetTestUsers{user: resetTestUser{ID: "42", Email: "person@example.test", Password: "old-hash"}}
	var link string
	var resetErr error
	client := resetLaravelClient(t, users, func(_ context.Context, _ *resetTestUser, generated string) error {
		link = generated
		return nil
	}, &resetErr)
	client.Get("/test/send-reset").AssertNoContent()
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	token := parsed.Path[strings.LastIndex(parsed.Path, "/")+1:]
	if token == "" {
		t.Fatalf("reset link has no token: %q", link)
	}

	entry, ok, err := cache.Get[map[string]any](client.Context(), "password_reset:web:"+users.user.ID)
	if err != nil || !ok {
		t.Fatalf("cached reset entry: present=%v err=%v", ok, err)
	}
	if _, hasToken := entry["token"]; hasToken {
		t.Fatalf("cached reset entry contains a raw token: %#v", entry)
	}
	signature, ok := entry["signature"].(string)
	if !ok || signature == "" || signature == token {
		t.Fatalf("cached reset signature = %#v; want opaque non-empty digest", entry["signature"])
	}

	path := "/test/reset?email=" + url.QueryEscape(users.user.Email) + "&token=" + url.QueryEscape(token)
	client.Get(path).AssertNoContent()
	if resetErr != nil {
		t.Fatalf("first reset failed: %v", resetErr)
	}
	firstHash := users.user.Password
	if firstHash == "old-hash" || firstHash == "correct horse battery staple" {
		t.Fatalf("password was not stored as a hash: %q", firstHash)
	}

	client.Get(path).AssertNoContent()
	var invalid *web.InputError
	if !errors.As(resetErr, &invalid) {
		t.Fatalf("reused token error = %v, want web.InputError", resetErr)
	}
	if users.user.Password != firstHash {
		t.Fatal("reusing the reset token changed the password again")
	}
}

func TestLaravelResetTokenExpiresAfterOneHour(t *testing.T) {
	users := &resetTestUsers{user: resetTestUser{ID: "42", Email: "person@example.test", Password: "old-hash"}}
	var link string
	var resetErr error
	client := resetLaravelClient(t, users, func(_ context.Context, _ *resetTestUser, generated string) error {
		link = generated
		return nil
	}, &resetErr)
	client.Freeze().Get("/test/send-reset").AssertNoContent()
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	token := parsed.Path[strings.LastIndex(parsed.Path, "/")+1:]
	client.Travel(time.Hour + time.Second)
	client.Get("/test/reset?email=" + url.QueryEscape(users.user.Email) + "&token=" + url.QueryEscape(token)).AssertNoContent()
	var invalid *web.InputError
	if !errors.As(resetErr, &invalid) {
		t.Fatalf("expired token error = %v, want web.InputError", resetErr)
	}
	if users.user.Password != "old-hash" {
		t.Fatal("expired token changed the password")
	}
}
