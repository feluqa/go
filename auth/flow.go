package auth

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"

	"go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/i18n"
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
	Verify   *Verification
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
	phone           PhoneOption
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

// Phone configures the optional phone field on registration. Phone is absent
// unless this option is explicitly supplied.
func (c *Config) Phone(option PhoneOption) *Config {
	c.phone = option
	steps := c.steps[:0]
	for _, step := range c.steps {
		if step.ID() != "auth.phone-verification" {
			steps = append(steps, step)
		}
	}
	c.steps = steps
	if option.verifier != nil {
		c.With(&phoneVerificationStep{verifier: option.verifier})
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
