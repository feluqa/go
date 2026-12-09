package panel_test

import (
	"errors"
	"testing"
	"time"

	authpkg "go.feluqa.numerimondes.com/auth"
	panelpkg "go.feluqa.numerimondes.com/panel"
	"go.laravel.com/web"
	"go.laravel.com/webtest"
)

func TestAuthConfigServesSchemaDrivenFlowComponent(t *testing.T) {
	p := &panelpkg.Panel{Prefix: "/panel", AllowGuests: true}
	p.Auth(authpkg.New())
	client := install(t, p)
	inertiaGet(client, "/panel/login").AssertOK().AssertInertia("feluqa/auth/Login").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("flow.id", "login")
		props.Equals("flow.action", "/panel/login")
		props.Equals("flow.method", "post")
		props.Equals("schema.kind", "form")
		props.Equals("schema.options.children.0.name", "email")
		props.Etc()
	})
}

func TestForgotFlowUsesOneResponseForAccountStates(t *testing.T) {
	delivered := []string{}
	config := authpkg.New().UseAdapters(authpkg.Adapters{
		ForgotMinimumDuration: 20 * time.Millisecond,
		SendResetLink: func(_ *web.Request, email string) error {
			if email == "existing@example.test" {
				delivered = append(delivered, email)
				return errors.New("mail transport failure")
			}
			return nil
		},
	})
	p := (&panelpkg.Panel{Prefix: "/panel", AllowGuests: true}).Auth(config)
	client := install(t, p).WithoutRedirects()
	for _, email := range []string{"existing@example.test", "missing@example.test"} {
		started := time.Now()
		response := client.From("/panel/forgot-password").WithHeader("X-Inertia", "true").PostJSON("/panel/forgot-password", map[string]string{"email": email})
		if response.Status < 300 || response.Status >= 400 {
			t.Fatalf("forgot response for %s: status %d body %s", email, response.Status, response.Body)
		}
		if elapsed := time.Since(started); elapsed < 20*time.Millisecond {
			t.Errorf("forgot response for %s completed too quickly: %s", email, elapsed)
		}
		response.AssertRedirectContains("/panel/forgot-password?status=If+the+account+exists")
	}
	if len(delivered) != 1 || delivered[0] != "existing@example.test" {
		t.Fatalf("reset notifications sent to %#v", delivered)
	}
}
