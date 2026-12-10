package panel_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	authpkg "go.feluqa.numerimondes.com/auth"
	"go.feluqa.numerimondes.com/forms"
	panelpkg "go.feluqa.numerimondes.com/panel"
	"go.laravel.com/urls"
	"go.laravel.com/web"
	"go.laravel.com/webtest"
)

type phoneFlowVerifier struct {
	code     string
	starts   int
	checks   int
	phone    string
	checkErr error
}

func (v *phoneFlowVerifier) Start(_ context.Context, target string) (string, error) {
	v.starts++
	v.phone = target
	return fmt.Sprintf("challenge-%d", v.starts), nil
}

func (v *phoneFlowVerifier) Check(_ context.Context, id, code string) error {
	v.checks++
	if id != fmt.Sprintf("challenge-%d", v.starts) || code != v.code {
		return authpkg.ErrInvalidCode
	}
	return v.checkErr
}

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

func TestPhoneRegistrationOTPContinuesToCreateUser(t *testing.T) {
	verifier := &phoneFlowVerifier{code: "123456"}
	var registered forms.Data
	config := authpkg.New().Phone(authpkg.Phone().Required().Verify(verifier)).UseAdapters(authpkg.Adapters{
		Register: func(_ *web.Request, data forms.Data) error {
			registered = data
			return nil
		},
	})
	client := install(t, (&panelpkg.Panel{Prefix: "/panel", AllowGuests: true}).Auth(config)).WithoutRedirects()

	inertiaGet(client, "/panel/register").AssertOK().AssertInertia("feluqa/auth/Register").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("schema.options.children.2.name", "phone")
		props.Equals("schema.options.children.2.kind", "tel")
		props.Equals("schema.options.children.2.options.required", true)
		props.Etc()
	})

	start := client.WithHeader("X-Inertia", "true").PostJSON("/panel/register", map[string]string{
		"name": "Ada", "email": "ada@example.test", "phone": "+15555550123",
		"password": "very-long-password", "password_confirmation": "very-long-password",
	})
	start.AssertRedirect("/panel/verify-phone")
	if verifier.starts != 1 || verifier.phone != "+15555550123" || registered != nil {
		t.Fatalf("start state: verifier=%#v registered=%#v", verifier, registered)
	}

	inertiaGet(client, "/panel/verify-phone").AssertOK().AssertInertia("feluqa/auth/VerifyPhone").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("flow.action", "/panel/verify-phone")
		props.Equals("verify.channel", "sms")
		props.Equals("verify.target", "+15555550123")
		props.Equals("verify.resendIn", 30)
		props.Etc()
	})

	wrong := client.WithHeader("X-Inertia", "true").PostJSON("/panel/verify-phone", map[string]string{"code": "000000"})
	wrong.AssertRedirectContains("/panel/verify-phone")
	if registered != nil || verifier.checks != 1 {
		t.Fatalf("wrong code created a user: checks=%d registered=%#v", verifier.checks, registered)
	}

	accepted := client.WithHeader("X-Inertia", "true").PostJSON("/panel/verify-phone", map[string]string{"code": "123456"})
	accepted.AssertRedirect("/panel/")
	if verifier.checks != 2 || registered == nil {
		t.Fatalf("verified registration did not complete: checks=%d registered=%#v", verifier.checks, registered)
	}
	if registered.String("phone") != "+15555550123" || registered.String("name") != "Ada" || registered.String("password_confirmation") != "" {
		t.Fatalf("registration data = %#v", registered)
	}
	if registered.String("phone_code") != "" || registered.String("phone_challenge_id") != "" {
		t.Fatalf("verification details leaked into user attributes: %#v", registered)
	}
	inertiaGet(client, "/panel/verify-phone").AssertRedirect("/panel/register")
}

func TestPasswordResetFlowHasNamedTokenRoute(t *testing.T) {
	p := (&panelpkg.Panel{Prefix: "/panel", AllowGuests: true}).Auth(authpkg.New())
	client := install(t, p)
	route, err := urls.Route(client.Context(), "password.reset", "token", "reset-token", "email", "person@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(route, "/panel/reset-password/reset-token?email=person%40example.test") {
		t.Fatalf("password.reset URL = %q", route)
	}
	inertiaGet(client, route).AssertOK().AssertInertia("feluqa/auth/ResetPassword").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("flow.action", "/panel/reset-password/reset-token")
		props.Etc()
	})
}

func TestEmailVerificationFlowRegistersSignedLinkRoute(t *testing.T) {
	var userID, emailHash string
	config := authpkg.New().UseAdapters(authpkg.Adapters{
		VerifyEmail: func(r *web.Request) error {
			userID = r.PathValue("id")
			emailHash = r.PathValue("hash")
			return nil
		},
	})
	client := install(t, (&panelpkg.Panel{Prefix: "/panel", AllowGuests: true}).Auth(config))
	route, err := urls.Route(client.Context(), "verification.verify", "id", "user-7", "hash", "email-digest")
	if err != nil {
		t.Fatal(err)
	}
	client.Get(route).AssertRedirect("/panel/")
	if userID != "user-7" || emailHash != "email-digest" {
		t.Fatalf("verification route params = %q, %q", userID, emailHash)
	}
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
