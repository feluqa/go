package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/mail"
	"slices"
	"strings"
	"time"

	"go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/i18n"
	lauth "go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/rate"
	"go.laravel.com/web"
)

//go:embed lang/*.json
var languageFiles embed.FS

var authCatalog = func() *i18n.Catalog {
	files, err := fs.Sub(languageFiles, "lang")
	if err != nil {
		panic(err)
	}
	catalog, err := i18n.Load(files, "en", []string{"en", "uk"})
	if err != nil {
		panic(err)
	}
	return catalog
}()

func message(locale, key, fallback string) string {
	value := authCatalog.T(locale, key, nil)
	if value == key {
		return fallback
	}
	return value
}

// FlowTitle returns the localized title for a built-in flow, or the flow ID
// for an application-defined flow without a registered title.
func FlowTitle(locale, id string) string {
	key := map[string]string{"login": "title_login", "register": "title_register", "forgot-password": "title_forgot_password", "reset-password": "title_reset_password", "verify-email": "title_verify_email"}[id]
	if key == "" {
		return id
	}
	return message(locale, key, id)
}

// Request is the panel-independent input to an authentication flow.
type Request struct {
	Context context.Context
	Web     *web.Request
	FlowID  string
	Values  map[string]string
	IP      string
	Locale  string
}

// Outcome describes a flow result without depending on panel HTTP types.
type Outcome struct {
	Redirect string
	Status   string
	Errors   map[string]string
	Intended bool
}

// Flow describes one authentication page and its submission behavior.
type Flow interface {
	ID() string
	Path() string
	Component() string
	Schema(*Request) forms.Schema
	Submit(*Request, forms.Data) (Outcome, error)
}

// Step is one conditional action in a flow pipeline.
type Step interface {
	ID() string
	Needed(*Request) bool
	Run(*Request, *State) (Outcome, error)
}

// State holds request-local flow values across pipeline steps.
type State struct{ Values map[string]any }

// Verifier starts and checks a challenge delivered outside the HTTP layer.
type Verifier interface {
	Start(context.Context, string) (challengeID string, err error)
	Check(context.Context, string, string) error
}

// Config is the immutable-at-mount registry of authentication flows.
type Config struct {
	flows           []Flow
	steps           []Step
	adapters        Adapters
	loginIdentifier string
}

// Adapters supply app-specific operations that Laravel keeps generic over the
// concrete user model. The framework still owns login, hashing, and reset-token
// validation through Laravel for Go.
type Adapters struct {
	Register              func(*web.Request, forms.Data) error
	SendResetLink         func(*web.Request, string) error
	ResetPassword         func(*web.Request, string, string, string) error
	VerifyEmail           func(*web.Request) error
	ForgotMinimumDuration time.Duration
}

// Defaults returns the built-in flow definitions. Flow handling is installed
// by the panel adapter, which supplies account storage and HTTP behavior.
func Defaults() []Flow {
	return New().flows
}

// New starts a flow registry with the default flow identifiers.
func New() *Config {
	c := &Config{loginIdentifier: "email"}
	c.flows = []Flow{&builtinFlow{id: "login", config: c}, &builtinFlow{id: "register", config: c}, &builtinFlow{id: "forgot-password", config: c}, &builtinFlow{id: "reset-password", config: c}, &builtinFlow{id: "verify-email", config: c}}
	return c
}

// LoginWith selects the login field used by Laravel's configured Users
// provider. Common choices are email, phone, and username.
func (c *Config) LoginWith(identifier string) *Config {
	identifier = strings.TrimSpace(identifier)
	if identifier != "" {
		c.loginIdentifier = identifier
	}
	return c
}

// UseAdapters installs app-specific registration and Laravel generic broker
// callbacks. Login remains handled directly by Laravel's auth.Attempt.
func (c *Config) UseAdapters(adapters Adapters) *Config { c.adapters = adapters; return c }

// Add appends a new flow. Duplicate identifiers are rejected by Validate.
func (c *Config) Add(f Flow) *Config {
	if f != nil {
		c.flows = append(c.flows, f)
	}
	return c
}

// Replace replaces a known flow; an unknown identifier is an error.
func (c *Config) Replace(id string, f Flow) error {
	if f == nil || strings.TrimSpace(id) == "" || f.ID() != id {
		return fmt.Errorf("auth: replacement flow must have ID %q", id)
	}
	for i, existing := range c.flows {
		if existing.ID() == id {
			c.flows[i] = f
			return nil
		}
	}
	return fmt.Errorf("auth: cannot replace unknown flow %q", id)
}

// Disable removes a known flow; an unknown identifier is an error.
func (c *Config) Disable(id string) error {
	for i, f := range c.flows {
		if f.ID() == id {
			c.flows = append(c.flows[:i], c.flows[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("auth: cannot disable unknown flow %q", id)
}

// With attaches a step to a flow registry.
func (c *Config) With(step Step) *Config {
	if step != nil {
		c.steps = append(c.steps, step)
	}
	return c
}

// Validate checks flow identifiers and paths before routes are registered.
func (c *Config) Validate() error {
	seen := map[string]bool{}
	for _, f := range c.flows {
		if f == nil || strings.TrimSpace(f.ID()) == "" || strings.TrimSpace(f.Path()) == "" {
			return errors.New("auth: flows require an ID and path")
		}
		if seen[f.ID()] {
			return fmt.Errorf("auth: duplicate flow %q", f.ID())
		}
		seen[f.ID()] = true
	}
	return nil
}

// Flows returns a copy of the configured flows.
func (c *Config) Flows() []Flow { return slices.Clone(c.flows) }

// Steps returns a copy of the configured steps.
func (c *Config) Steps() []Step { return slices.Clone(c.steps) }

// RunSteps executes configured conditional steps in declaration order. The
// first non-empty outcome ends the pipeline and reports handled=true.
func (c *Config) RunSteps(req *Request, state *State) (out Outcome, handled bool, err error) {
	if state == nil {
		state = &State{Values: map[string]any{}}
	}
	for _, step := range c.steps {
		if !step.Needed(req) {
			continue
		}
		out, err = step.Run(req, state)
		if err != nil {
			return Outcome{}, true, err
		}
		if out.Redirect != "" || out.Status != "" || len(out.Errors) > 0 || out.Intended {
			return out, true, nil
		}
	}
	return Outcome{}, false, nil
}

type builtinFlow struct {
	id     string
	config *Config
}

func (f *builtinFlow) ID() string { return f.id }
func (f *builtinFlow) Path() string {
	if f.id == "reset-password" {
		return "/reset-password/{token}"
	}
	return "/" + f.id
}
func (f *builtinFlow) Component() string {
	name := map[string]string{"login": "Login", "register": "Register", "forgot-password": "ForgotPassword", "reset-password": "ResetPassword", "verify-email": "VerifyEmail"}[f.id]
	return "feluqa/auth/" + name
}

func (f *builtinFlow) Schema(req *Request) forms.Schema {
	locale := "en"
	if req != nil && req.Locale != "" {
		locale = req.Locale
	} else if req != nil && req.Context != nil {
		locale = i18n.Locale(req.Context)
	}
	label := func(key, fallback string) string { return message(locale, key, fallback) }
	fields := map[string][]forms.FieldSchema{
		"login":           {{Kind: "email", Name: "email", Options: map[string]any{"label": label("email", "Email"), "required": true, "autocomplete": "username"}}, {Kind: "password", Name: "password", Options: map[string]any{"label": label("password", "Password"), "required": true, "autocomplete": "current-password"}}},
		"register":        {{Kind: "text", Name: "name", Options: map[string]any{"label": label("name", "Name"), "required": true, "autocomplete": "name"}}, {Kind: "email", Name: "email", Options: map[string]any{"label": label("email", "Email"), "required": true, "autocomplete": "email"}}, {Kind: "password", Name: "password", Options: map[string]any{"label": label("password", "Password"), "required": true, "autocomplete": "new-password"}}, {Kind: "password", Name: "password_confirmation", Options: map[string]any{"label": label("confirm_password", "Confirm password"), "required": true, "autocomplete": "new-password"}}},
		"forgot-password": {{Kind: "email", Name: "email", Options: map[string]any{"label": label("email", "Email"), "required": true, "autocomplete": "email"}}},
		"reset-password":  {{Kind: "password", Name: "password", Options: map[string]any{"label": label("password", "Password"), "required": true, "autocomplete": "new-password"}}, {Kind: "password", Name: "password_confirmation", Options: map[string]any{"label": label("confirm_password", "Confirm password"), "required": true, "autocomplete": "new-password"}}},
		"verify-email":    {},
	}[f.id]
	if f.id == "login" && f.config != nil && f.config.loginIdentifier != "email" {
		fields[0].Kind = "text"
		fields[0].Name = f.config.loginIdentifier
		fields[0].Options = map[string]any{"label": f.config.loginIdentifier, "required": true, "autocomplete": "username"}
	}
	children := make([]any, 0, len(fields))
	for _, field := range fields {
		children = append(children, map[string]any{"kind": field.Kind, "name": field.Name, "options": field.Options, "meta": map[string]any{}})
	}
	return forms.Schema{Kind: "form", Name: f.id, Meta: map[string]any{}, Options: map[string]any{"name": f.id, "children": children}}
}

func (f *builtinFlow) Submit(req *Request, data forms.Data) (Outcome, error) {
	if req == nil || req.Web == nil {
		return Outcome{}, errors.New("auth: flow requires a Laravel web request")
	}
	switch f.id {
	case "login":
		identifier := "email"
		if f.config != nil && f.config.loginIdentifier != "" {
			identifier = f.config.loginIdentifier
		}
		login := strings.TrimSpace(data.String(identifier))
		if identifier == "email" {
			login = strings.ToLower(login)
		}
		if err := limit(req.Web, "auth:login", req.IP, login, rate.PerMinute(5)); err != nil {
			return Outcome{}, err
		}
		if err := lauth.Attempt(req.Web, login, data.String("password"), false); err != nil {
			var invalid *web.InputError
			if errors.As(err, &invalid) {
				return Outcome{Errors: map[string]string{"credentials": message(req.Locale, "invalid_credentials", "These credentials do not match our records.")}}, nil
			}
			return Outcome{}, err
		}
		return Outcome{Intended: true}, nil
	case "register":
		if f.config.adapters.Register == nil {
			return Outcome{}, errors.New("auth: registration adapter is not configured")
		}
		if validation := validateRegister(req, data); len(validation) > 0 {
			return Outcome{Errors: validation}, nil
		}
		if !sameSecret(data.String("password"), data.String("password_confirmation")) {
			return Outcome{Errors: map[string]string{"password": message(req.Locale, "password_confirmation", "The password confirmation does not match.")}}, nil
		}
		email := strings.ToLower(strings.TrimSpace(data.String("email")))
		data["name"] = strings.TrimSpace(data.String("name"))
		data["email"] = email
		if err := limit(req.Web, "auth:register", req.IP, email, rate.PerMinute(5)); err != nil {
			return Outcome{}, err
		}
		state := &State{Values: map[string]any{}}
		for key, value := range data {
			state.Values[key] = value
		}
		state.Values["email"] = email
		stepOutcome, handled, err := f.config.RunSteps(req, state)
		if err != nil {
			return Outcome{}, err
		}
		if handled {
			return stepOutcome, nil
		}
		registration := forms.Data{}
		for key, value := range data {
			if key != "password_confirmation" {
				registration[key] = value
			}
		}
		if err := f.config.adapters.Register(req.Web, registration); err != nil {
			return Outcome{}, err
		}
		return Outcome{Redirect: "/"}, nil
	case "forgot-password":
		if f.config.adapters.SendResetLink == nil {
			return Outcome{}, errors.New("auth: password reset adapter is not configured")
		}
		email := strings.ToLower(strings.TrimSpace(data.String("email")))
		if email == "" {
			return Outcome{Errors: map[string]string{"email": message(req.Locale, "required", "This field is required.")}}, nil
		}
		if !validEmail(email) {
			return Outcome{Errors: map[string]string{"email": message(req.Locale, "invalid_email", "Enter a valid email address.")}}, nil
		}
		if err := limit(req.Web, "auth:forgot", req.IP, email, rate.PerMinute(3)); err != nil {
			return Outcome{}, err
		}
		started := time.Now()
		err := f.config.adapters.SendResetLink(req.Web, email)
		minimum := f.config.adapters.ForgotMinimumDuration
		if minimum == 0 {
			minimum = 75 * time.Millisecond
		}
		if delay := minimum - time.Since(started); delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-req.Web.Done():
				timer.Stop()
				return Outcome{}, req.Web.Err()
			case <-timer.C:
			}
		}
		// Laravel's reset broker skips unknown accounts. A delivery failure can
		// therefore occur only for a known account; report it internally while
		// preserving the same public response for both account states.
		if err != nil {
			req.Web.Report(err)
		}
		return Outcome{Status: message(req.Locale, "reset_sent", "If the account exists, a reset link has been sent.")}, nil
	case "reset-password":
		if f.config.adapters.ResetPassword == nil {
			return Outcome{}, errors.New("auth: password reset adapter is not configured")
		}
		if req.Values["email"] == "" || req.Values["token"] == "" {
			return Outcome{Errors: map[string]string{"email": message(req.Locale, "reset_invalid", "This password reset token is invalid.")}}, nil
		}
		if len(data.String("password")) < 12 {
			return Outcome{Errors: map[string]string{"password": message(req.Locale, "password_minimum", "The password must be at least 12 characters.")}}, nil
		}
		if !sameSecret(data.String("password"), data.String("password_confirmation")) {
			return Outcome{Errors: map[string]string{"password": message(req.Locale, "password_confirmation", "The password confirmation does not match.")}}, nil
		}
		if err := f.config.adapters.ResetPassword(req.Web, req.Values["email"], req.Values["token"], data.String("password")); err != nil {
			var invalid *web.InputError
			if errors.As(err, &invalid) {
				return Outcome{Errors: map[string]string{"email": message(req.Locale, "reset_invalid", "This password reset token is invalid.")}}, nil
			}
			return Outcome{}, err
		}
		return Outcome{Redirect: "/login", Status: message(req.Locale, "password_reset", "Your password has been reset.")}, nil
	case "verify-email":
		if f.config.adapters.VerifyEmail == nil {
			return Outcome{}, errors.New("auth: email verification adapter is not configured")
		}
		if err := f.config.adapters.VerifyEmail(req.Web); err != nil {
			return Outcome{}, err
		}
		return Outcome{Redirect: "/"}, nil
	default:
		return Outcome{}, fmt.Errorf("auth: no submit handler for flow %q", f.id)
	}
}

func sameSecret(a, b string) bool {
	return len(a) == len(b) && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func validateRegister(req *Request, data forms.Data) map[string]string {
	validation := map[string]string{}
	for _, key := range []string{"name", "email", "password", "password_confirmation"} {
		if strings.TrimSpace(data.String(key)) == "" {
			validation[key] = message(req.Locale, "required", "This field is required.")
		}
	}
	email := strings.TrimSpace(data.String("email"))
	if email != "" && !validEmail(email) {
		validation["email"] = message(req.Locale, "invalid_email", "Enter a valid email address.")
	}
	if password := data.String("password"); password != "" && len(password) < 12 {
		validation["password"] = message(req.Locale, "password_minimum", "The password must be at least 12 characters.")
	}
	return validation
}

func validEmail(value string) bool {
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value && !strings.ContainsAny(value, " \t\r\n")
}

func limit(r *web.Request, prefix, ip, target string, l rate.Limit) error {
	if ip == "" {
		ip = r.RemoteAddr
		if host, _, err := net.SplitHostPort(ip); err == nil {
			ip = host
		}
	}
	if ip != "" {
		if _, err := rate.Attempt(r, prefix+":ip:"+ip, l); err != nil {
			return err
		}
	}
	if target != "" {
		sum := sha256.Sum256([]byte(target))
		if _, err := rate.Attempt(r, prefix+":target:"+hex.EncodeToString(sum[:]), l); err != nil {
			return err
		}
	}
	return nil
}

// UserStore creates a user for a registration flow. Implementations should
// map only approved profile fields and persist passwordHash as password.
type UserStore[U lauth.Authenticatable] interface {
	Create(context.Context, forms.Data) (*U, error)
}

// RegisterWith builds the default registration adapter on Laravel's hasher
// and session login primitives.
func RegisterWith[U lauth.Authenticatable](store UserStore[U]) func(*web.Request, forms.Data) error {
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
		return lauth.Login[U](r, user, false)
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
