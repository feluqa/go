package auth

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.feluqa.numerimondes.com/forms"
	laravel "go.laravel.com"
	lauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

const modelTestUserTable = "auth_model_users"

// modelTestUser is the conventional user shape NewForModel supports: writable
// Name, Email, and Password strings plus Laravel's verification fields.
type modelTestUser struct {
	ID              int64
	Name            string
	Email           string
	EmailVerifiedAt *time.Time
	Password        string
	RememberToken   *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (modelTestUser) TableName() string { return modelTestUserTable }

func (u modelTestUser) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }
func (u modelTestUser) AuthPassword() string   { return u.Password }
func (u modelTestUser) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}
func (u modelTestUser) HasVerifiedEmail() bool       { return u.EmailVerifiedAt != nil }
func (u modelTestUser) EmailForVerification() string { return u.Email }

func createModelTestUsers(ctx context.Context) error {
	return db.From(ctx).Schema().Create(ctx, modelTestUserTable, func(table *db.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
}

// failingTransport makes queued mail fail at delivery so a test can observe
// what registration has already persisted and authenticated before the
// verification email goes out.
type failingTransport struct{ calls int }

func (t *failingTransport) Send(context.Context, *mail.Email) error {
	t.calls++
	return errors.New("mail transport is down")
}

type modelAuthForm struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	Password     string `json:"password"`
	Confirmation string `json:"password_confirmation"`
}

func modelFlowByID(cfg *Config, id string) Flow {
	for _, flow := range cfg.Flows() {
		if flow.ID() == id {
			return flow
		}
	}
	return nil
}

func modelFlowResponse(r *web.Request, cfg *Config, id string, values map[string]string, data forms.Data) *web.Response {
	flow := modelFlowByID(cfg, id)
	if flow == nil {
		return web.Fail(fmt.Errorf("auth: flow %q is not configured", id))
	}
	out, err := flow.Submit(&Request{Context: r.Context(), Web: r, FlowID: id, Values: values, Locale: "en", IP: "127.0.0.1"}, data)
	if err != nil {
		return web.Fail(err)
	}
	if len(out.Errors) > 0 {
		return web.JSON(out.Errors).WithStatus(422)
	}
	if out.Status != "" {
		return web.Text(out.Status)
	}
	return web.NoContent()
}

func modelAuthRoutes(cfg *Config) func(*routing.Router, *config.Config) {
	return func(route *routing.Router, _ *config.Config) {
		route.Get("/reset-password/{token}", func(*web.Request) *web.Response { return web.NoContent() }).Name("password.reset")
		route.Get("/verify-email/{id}/{hash}", func(r *web.Request) *web.Response {
			return modelFlowResponse(r, cfg, "verify-email", nil, forms.Data{})
		}).Name("verification.verify")
		route.Post("/test/register", func(r *web.Request) *web.Response {
			var in modelAuthForm
			if err := r.BindInto(&in); err != nil {
				return web.Fail(err)
			}
			return modelFlowResponse(r, cfg, "register", nil, forms.Data{
				"name": in.Name, "email": in.Email,
				"password": in.Password, "password_confirmation": in.Confirmation,
			})
		})
		route.Post("/test/login", func(r *web.Request) *web.Response {
			var in modelAuthForm
			if err := r.BindInto(&in); err != nil {
				return web.Fail(err)
			}
			return modelFlowResponse(r, cfg, "login", nil, forms.Data{"email": in.Email, "password": in.Password})
		})
		route.Post("/test/forgot-password", func(r *web.Request) *web.Response {
			var in modelAuthForm
			if err := r.BindInto(&in); err != nil {
				return web.Fail(err)
			}
			return modelFlowResponse(r, cfg, "forgot-password", nil, forms.Data{"email": in.Email})
		})
		route.Post("/test/reset-password", func(r *web.Request) *web.Response {
			var in modelAuthForm
			if err := r.BindInto(&in); err != nil {
				return web.Fail(err)
			}
			values := map[string]string{"email": r.URL.Query().Get("email"), "token": r.URL.Query().Get("token")}
			return modelFlowResponse(r, cfg, "reset-password", values, forms.Data{
				"password": in.Password, "password_confirmation": in.Confirmation,
			})
		})
		route.Get("/test/logout", func(r *web.Request) *web.Response {
			if err := lauth.Logout(r); err != nil {
				return web.Fail(err)
			}
			return web.NoContent()
		})
		route.Get("/test/whoami", func(r *web.Request) *web.Response {
			if lauth.Check(r) {
				return web.Text("member")
			}
			return web.Text("guest")
		})
	}
}

func newModelAuthHarness(t *testing.T, failMail bool) (*laraveltest.Client, *mailtest.Fake, *failingTransport) {
	t.Helper()
	cfg := NewForModel[modelTestUser]()
	failing := &failingTransport{}
	options := laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{{Name: "2026_12_10_000001_create_auth_model_users", Run: createModelTestUsers}},
		Routes:     laravel.Routes{Web: modelAuthRoutes(cfg)},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(lauth.Session[modelTestUser]{})
		},
	}
	env := map[string]string{"DATABASE_URL": "sqlite::memory:"}
	if failMail {
		options.Mailers = map[string]mail.Transport{"failing": failing}
		env["MAIL_MAILER"] = "failing"
	}
	client := laraveltest.New(t, options, laraveltest.Env(env), laraveltest.RefreshDatabase)
	var fake *mailtest.Fake
	if !failMail {
		fake = mailtest.New(client)
	}
	return client, fake, failing
}

func registerModelUser(t *testing.T, client *laraveltest.Client, email, password string) {
	t.Helper()
	client.Post("/test/register", url.Values{
		"name": {"Ada Lovelace"}, "email": {email},
		"password": {password}, "password_confirmation": {password},
	}).AssertNoContent()
}

func findModelUser(t *testing.T, client *laraveltest.Client, email string) modelTestUser {
	t.Helper()
	user, err := model.Query[modelTestUser]().Where("email", "=", email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func TestNewForModelRegistersHashedUserAndQueuesVerification(t *testing.T) {
	client, fake, _ := newModelAuthHarness(t, false)
	const password = "correct horse battery staple"
	registerModelUser(t, client, "Ada@Example.Test", password)

	user := findModelUser(t, client, "ada@example.test")
	if user.ID == 0 {
		t.Fatal("registration did not create a user row")
	}
	if user.Password == password || !hash.Check(password, user.Password) {
		t.Fatalf("stored password is not a hash of the submitted password: %q", user.Password)
	}
	if user.EmailVerifiedAt != nil {
		t.Fatal("registration marked the email verified before the link was used")
	}

	queued := fake.Queued[lauth.VerificationEmail]()
	if len(queued) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(queued))
	}
	link, err := url.Parse(queued[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	if want := "/verify-email/" + strconv.FormatInt(user.ID, 10) + "/"; !strings.HasPrefix(link.Path, want) {
		t.Fatalf("verification link path = %q, want prefix %q", link.Path, want)
	}
	if queued[0].HasTo("ada@example.test") == false {
		t.Fatalf("verification email recipients = %#v", queued[0].To)
	}

	client.Get("/test/whoami").AssertSee("member")

	client.Get("/test/logout").AssertNoContent()
	client.Get("/test/whoami").AssertSee("guest")
	client.Post("/test/login", url.Values{"email": {"ada@example.test"}, "password": {password}}).AssertNoContent()
	client.Get("/test/whoami").AssertSee("member")
}

func TestNewForModelVerificationLinkMarksEmailVerified(t *testing.T) {
	client, fake, _ := newModelAuthHarness(t, false)
	const password = "correct horse battery staple"
	registerModelUser(t, client, "ada@example.test", password)

	queued := fake.Queued[lauth.VerificationEmail]()
	if len(queued) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(queued))
	}
	link, err := url.Parse(queued[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.Get(link.RequestURI()).AssertNoContent()
	user := findModelUser(t, client, "ada@example.test")
	if user.EmailVerifiedAt == nil {
		t.Fatal("the signed verification link did not mark the email verified")
	}

	client.Get(link.RequestURI()).AssertNoContent()
	if again := findModelUser(t, client, "ada@example.test"); again.EmailVerifiedAt == nil {
		t.Fatal("verification was lost on a repeated signed link")
	}
}

func TestNewForModelResetLinkIsSingleUseAndUpdatesHashedPassword(t *testing.T) {
	client, fake, _ := newModelAuthHarness(t, false)
	const oldPassword = "original correct horse battery"
	oldHash, err := hash.Hasher{Rounds: hash.MinRounds}.Make(oldPassword)
	if err != nil {
		t.Fatal(err)
	}
	user := modelTestUser{Name: "Ada Lovelace", Email: "ada@example.test", Password: oldHash}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.Post("/test/forgot-password", url.Values{"email": {"ada@example.test"}}).AssertOK()
	queued := fake.Queued[lauth.ResetPasswordEmail]()
	if len(queued) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(queued))
	}
	link, err := url.Parse(queued[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := link.Path[strings.LastIndex(link.Path, "/")+1:]
	if token == "" {
		t.Fatalf("reset link has no token: %q", link)
	}

	const newPassword = "new correct horse battery"
	reset := "/test/reset-password?email=" + url.QueryEscape("ada@example.test") + "&token=" + url.QueryEscape(token)
	client.Post(reset, url.Values{"password": {newPassword}, "password_confirmation": {newPassword}}).AssertOK().AssertSee("Your password has been reset.")

	updated, err := model.Find[modelTestUser](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Password == newPassword || !hash.Check(newPassword, updated.Password) {
		t.Fatalf("reset password is not a hash of the new password: %q", updated.Password)
	}
	if hash.Check(oldPassword, updated.Password) {
		t.Fatal("reset password still matches the original password")
	}

	client.Post(reset, url.Values{"password": {"another horse battery"}, "password_confirmation": {"another horse battery"}}).AssertStatus(422)
	afterReuse, err := model.Find[modelTestUser](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterReuse.Password != updated.Password {
		t.Fatal("reusing the reset token changed the password again")
	}
}

func TestNewForModelKeepsCreatedAccountAndSessionWhenVerificationMailFails(t *testing.T) {
	client, _, transport := newModelAuthHarness(t, true)
	const password = "correct horse battery staple"
	client.Post("/test/register", url.Values{
		"name": {"Ada Lovelace"}, "email": {"ada@example.test"},
		"password": {password}, "password_confirmation": {password},
	}).AssertStatus(500)

	if transport.calls == 0 {
		t.Fatal("registration did not attempt to deliver the verification email")
	}
	user := findModelUser(t, client, "ada@example.test")
	if user.ID == 0 || !hash.Check(password, user.Password) {
		t.Fatalf("registration did not leave a hashed account behind: %#v", user)
	}
	if user.EmailVerifiedAt != nil {
		t.Fatal("a failed verification mail marked the email verified")
	}

	// Deliberate current behavior: the account is persisted and the session is
	// authenticated even though Register returns the mail delivery error.
	client.Get("/test/whoami").AssertSee("member")
}

// TestNewForModelZeroConfigurationHostedJourney proves the zero-configuration
// acceptance: a minimal Laravel client with a conventional user model, a
// session, and named routes — and NO explicit auth adapters — completes the
// whole hosted-panel journey through the flow layer: register, sign out, log
// in, request a reset link, reset the password, log in with the new password,
// and verify the email from the queued signed link.
func TestNewForModelZeroConfigurationHostedJourney(t *testing.T) {
	client, fake, _ := newModelAuthHarness(t, false)
	const password = "correct horse battery staple"

	// Register with zero adapters: the account is created hashed and signed in.
	registerModelUser(t, client, "Ada@Example.Test", password)
	user := findModelUser(t, client, "ada@example.test")
	if user.ID == 0 {
		t.Fatal("registration did not create a user row")
	}
	client.Get("/test/whoami").AssertSee("member")

	// The registration email and the reset email are both queued through
	// Laravel's configured mail transport, with no application mail adapter.
	if queued := fake.Queued[lauth.VerificationEmail](); len(queued) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(queued))
	}

	// Sign out and log back in through the login flow.
	client.Get("/test/logout").AssertNoContent()
	client.Post("/test/login", url.Values{"email": {"ada@example.test"}, "password": {password}}).AssertNoContent()
	client.Get("/test/whoami").AssertSee("member")

	// Forgot-password queues the reset link for the known account.
	client.Post("/test/forgot-password", url.Values{"email": {"ada@example.test"}}).AssertOK()
	resetQueued := fake.Queued[lauth.ResetPasswordEmail]()
	if len(resetQueued) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(resetQueued))
	}
	link, err := url.Parse(resetQueued[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := link.Path[strings.LastIndex(link.Path, "/")+1:]
	if token == "" {
		t.Fatalf("reset link has no token: %q", link)
	}

	// Reset the password through the reset-password flow with the emailed token.
	const newPassword = "new correct horse battery"
	reset := "/test/reset-password?email=" + url.QueryEscape("ada@example.test") + "&token=" + url.QueryEscape(token)
	client.Post(reset, url.Values{"password": {newPassword}, "password_confirmation": {newPassword}}).AssertOK().AssertSee("Your password has been reset.")

	// The original password is rejected and the new one signs in.
	client.Get("/test/logout").AssertNoContent()
	client.Post("/test/login", url.Values{"email": {"ada@example.test"}, "password": {password}}).AssertStatus(422)
	client.Post("/test/login", url.Values{"email": {"ada@example.test"}, "password": {newPassword}}).AssertNoContent()
	client.Get("/test/whoami").AssertSee("member")

	// Verify the email from the queued signed link through the verify-email flow.
	verification, err := url.Parse(fake.Queued[lauth.VerificationEmail]()[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(verification.RequestURI()).AssertNoContent()
	if verified := findModelUser(t, client, "ada@example.test"); verified.EmailVerifiedAt == nil {
		t.Fatal("the signed verification link did not mark the email verified")
	}
}
