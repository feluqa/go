package panel_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	authpkg "go.feluqa.numerimondes.com/auth"
	"go.feluqa.numerimondes.com/forms"
	panelpkg "go.feluqa.numerimondes.com/panel"
	laravel "go.laravel.com"
	lauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"
	"go.laravel.com/rate"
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

func TestLoginRateLimitCoversIPAndTarget(t *testing.T) {
	cases := []struct {
		name  string
		ip    func(int) string
		email func(int) string
	}{
		{name: "IP", ip: func(int) string { return "192.0.2.10" }, email: func(i int) string { return fmt.Sprintf("person-%d@example.test", i) }},
		{name: "target", ip: func(i int) string { return fmt.Sprintf("192.0.2.%d", i+10) }, email: func(int) string { return "same@example.test" }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			client := install(t, (&panelpkg.Panel{Prefix: "/panel", AllowGuests: true}).Auth(authpkg.New())).WithoutRedirects()
			for i := 0; i < 5; i++ {
				response := client.WithIP(test.ip(i)).WithHeader("X-Inertia", "true").PostJSON("/panel/login", map[string]string{
					"email": test.email(i), "password": "not-a-real-password",
				})
				if response.Status == 429 {
					t.Fatalf("request %d was unexpectedly rate-limited", i+1)
				}
			}
			response := client.WithIP(test.ip(6)).WithHeader("X-Inertia", "true").PostJSON("/panel/login", map[string]string{
				"email": test.email(6), "password": "not-a-real-password",
			})
			if response.Status != 429 {
				t.Fatalf("sixth request status = %d, want 429; body: %s", response.Status, response.Body)
			}
		})
	}
}

type loginRouteUser struct {
	ID       string
	Password string
}

func (u loginRouteUser) AuthIdentifier() string    { return u.ID }
func (u loginRouteUser) AuthPassword() string      { return u.Password }
func (u loginRouteUser) AuthRememberToken() string { return "" }

type loginRouteUsers struct{}

func (loginRouteUsers) Find(context.Context, string) (*loginRouteUser, error) {
	return nil, nil
}
func (loginRouteUsers) FindForLogin(context.Context, string) (*loginRouteUser, error) {
	return nil, nil
}
func (loginRouteUsers) UpdatePassword(context.Context, *loginRouteUser, string) error {
	return nil
}
func (loginRouteUsers) UpdateRememberToken(context.Context, *loginRouteUser, string) error {
	return nil
}

func TestInvalidLoginDoesNotRevealAccountOrPassword(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{panelpkg.New((&panelpkg.Panel{Prefix: "/panel", AllowGuests: true}).Auth(authpkg.New()))},
		Users:    []laravel.UserProvider{laravel.Users[loginRouteUser](loginRouteUsers{})},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(inertia.Middleware{}, lauth.Session[loginRouteUser]{})
		},
	}, laraveltest.Env(map[string]string{"SESSION_DRIVER": "memory", "INERTIA_SSR": "false"})).WithoutRedirects()
	email := "private-login@example.test"
	password := "submitted-secret-password"
	response := client.WithIP("192.0.2.90").From("/panel/login").WithHeader("X-Inertia", "true").PostJSON("/panel/login", map[string]string{
		"email": email, "password": password,
	})
	if response.Status < 300 || response.Status >= 400 {
		t.Fatalf("invalid login status = %d, want redirect; body: %s", response.Status, response.Body)
	}
	if strings.Contains(response.Body, email) || strings.Contains(response.Body, password) {
		t.Fatalf("invalid login response echoed submitted credentials: %s", response.Body)
	}

	page := inertiaGet(client, "/panel/login")
	page.AssertOK().AssertSee(`"credentials"`).AssertSee("These credentials do not match our records.")
	if strings.Contains(page.Body, email) || strings.Contains(page.Body, password) {
		t.Fatalf("login page echoed submitted credentials: %s", page.Body)
	}
}

func TestForgotPasswordRateLimitCoversIPAndTarget(t *testing.T) {
	cases := []struct {
		name  string
		ip    func(int) string
		email func(int) string
	}{
		{name: "IP", ip: func(int) string { return "192.0.2.20" }, email: func(i int) string { return fmt.Sprintf("person-%d@example.test", i) }},
		{name: "target", ip: func(i int) string { return fmt.Sprintf("192.0.2.%d", i+20) }, email: func(int) string { return "same@example.test" }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			config := authpkg.New().UseAdapters(authpkg.Adapters{
				ForgotMinimumDuration: time.Millisecond,
				SendResetLink:         func(*web.Request, string) error { return nil },
			})
			client := install(t, (&panelpkg.Panel{Prefix: "/panel", AllowGuests: true}).Auth(config)).WithoutRedirects()
			for i := 0; i < 3; i++ {
				response := client.WithIP(test.ip(i)).WithHeader("X-Inertia", "true").PostJSON("/panel/forgot-password", map[string]string{"email": test.email(i)})
				if response.Status == 429 {
					t.Fatalf("request %d was unexpectedly rate-limited", i+1)
				}
			}
			response := client.WithIP(test.ip(4)).WithHeader("X-Inertia", "true").PostJSON("/panel/forgot-password", map[string]string{"email": test.email(4)})
			if response.Status != 429 {
				t.Fatalf("fourth request status = %d, want 429; body: %s", response.Status, response.Body)
			}
		})
	}
}

type routeOTPLimiter struct {
	mu     sync.Mutex
	counts map[string]int
}

func (l *routeOTPLimiter) Allow(_ context.Context, key string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.counts == nil {
		l.counts = map[string]int{}
	}
	l.counts[key]++
	if l.counts[key] > 5 {
		return &rate.TooManyAttemptsError{Limit: 5, RetryAfter: time.Minute}
	}
	return nil
}

type routeOTPCheckLimiter struct {
	mu     sync.Mutex
	counts map[string]int
}

func (l *routeOTPCheckLimiter) Allow(_ context.Context, key string) error {
	if !strings.HasPrefix(key, "otp-check:") {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.counts == nil {
		l.counts = map[string]int{}
	}
	l.counts[key]++
	if l.counts[key] > 5 {
		return &rate.TooManyAttemptsError{Limit: 5, RetryAfter: time.Minute}
	}
	return nil
}

type routeOTPSender struct{}

func (routeOTPSender) Send(context.Context, string, string) error { return nil }

func TestPhoneOTPStartRateLimitCoversIPAndTarget(t *testing.T) {
	for _, bucket := range []string{"IP", "target"} {
		t.Run(bucket, func(t *testing.T) {
			limiter := &routeOTPLimiter{}
			now := time.Now()
			store := &authpkg.MemoryChallengeStore{Now: func() time.Time { return now }}
			verifier := &authpkg.OTPVerifier{
				Store: store, Sender: routeOTPSender{}, Limiter: limiter,
				Secret: []byte(strings.Repeat("s", 32)),
			}
			for i := 0; i < 6; i++ {
				// The target bucket is isolated from the store's resend cooldown.
				now = now.Add(authpkg.ResendCooldown + time.Second)
				ip := fmt.Sprintf("192.0.2.%d", i+1)
				phone := "+15555550123"
				if bucket == "IP" {
					ip = "192.0.2.80"
					phone = fmt.Sprintf("+15555550%03d", i+1)
				}
				config := authpkg.New().Phone(authpkg.Phone().Required().Verify(verifier)).UseAdapters(authpkg.Adapters{
					Register: func(*web.Request, forms.Data) error { return nil },
				})
				client := install(t, (&panelpkg.Panel{Prefix: "/panel", AllowGuests: true}).Auth(config)).WithoutRedirects()
				response := client.WithIP(ip).WithHeader("X-Inertia", "true").PostJSON("/panel/register", map[string]string{
					"name": "Ada", "email": fmt.Sprintf("ada-%d@example.test", i), "phone": phone,
					"password": "very-long-password", "password_confirmation": "very-long-password",
				})
				if i < 5 && response.Status != 302 {
					t.Fatalf("request %d status = %d, want redirect; body: %s", i+1, response.Status, response.Body)
				}
				if i == 5 && response.Status != 429 {
					t.Fatalf("sixth request status = %d, want 429; body: %s", response.Status, response.Body)
				}
			}
		})
	}
}

func TestPhoneOTPCheckRateLimitCoversIPAndTarget(t *testing.T) {
	for _, bucket := range []string{"IP", "target"} {
		t.Run(bucket, func(t *testing.T) {
			limiter := &routeOTPCheckLimiter{}
			now := time.Now()
			store := &authpkg.MemoryChallengeStore{Now: func() time.Time { return now }}
			verifier := &authpkg.OTPVerifier{
				Store: store, Sender: routeOTPSender{}, Limiter: limiter,
				Secret: []byte(strings.Repeat("c", 32)),
			}
			config := authpkg.New().Phone(authpkg.Phone().Required().Verify(verifier)).UseAdapters(authpkg.Adapters{
				Register: func(*web.Request, forms.Data) error { return nil },
			})
			for i := 0; i < 6; i++ {
				now = now.Add(authpkg.ResendCooldown + time.Second)
				ip := fmt.Sprintf("192.0.2.%d", i+1)
				phone := "+15555550123"
				if bucket == "IP" {
					ip = "192.0.2.90"
					phone = fmt.Sprintf("+15555551%03d", i+1)
				}
				client := install(t, (&panelpkg.Panel{Prefix: "/panel", AllowGuests: true}).Auth(config)).WithoutRedirects()
				started := client.WithIP(ip).WithHeader("X-Inertia", "true").PostJSON("/panel/register", map[string]string{
					"name": "Ada", "email": fmt.Sprintf("ada-check-%d@example.test", i), "phone": phone,
					"password": "very-long-password", "password_confirmation": "very-long-password",
				})
				if started.Status != 302 {
					t.Fatalf("request %d challenge start status = %d, want redirect; body: %s", i+1, started.Status, started.Body)
				}
				checked := client.WithIP(ip).WithHeader("X-Inertia", "true").PostJSON("/panel/verify-phone", map[string]string{"code": "000000"})
				if i < 5 && checked.Status != 302 {
					t.Fatalf("request %d check status = %d, want redirect; body: %s", i+1, checked.Status, checked.Body)
				}
				if i == 5 && checked.Status != 429 {
					t.Fatalf("sixth check status = %d, want 429; body: %s", checked.Status, checked.Body)
				}
			}
		})
	}
}
