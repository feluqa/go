package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/i18n"
	lauth "go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/web"
)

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
	if f.id == "register" && f.config != nil && f.config.phone.enabled {
		phone := forms.FieldSchema{Kind: "tel", Name: "phone", Options: map[string]any{"label": label("phone", "Phone"), "required": f.config.phone.required, "autocomplete": "tel"}}
		fields = append(fields[:2], append([]forms.FieldSchema{phone}, fields[2:]...)...)
	}
	if f.id == "login" && f.config != nil && f.config.loginIdentifier != "email" {
		fields[0].Kind = "text"
		if f.config.loginIdentifier == "phone" {
			fields[0].Kind = "tel"
		}
		fields[0].Name = f.config.loginIdentifier
		fields[0].Options = map[string]any{"label": label(f.config.loginIdentifier, f.config.loginIdentifier), "required": true, "autocomplete": "username"}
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
		if validation := validateRegister(req, data, f.config.phone); len(validation) > 0 {
			return Outcome{Errors: validation}, nil
		}
		if !sameSecret(data.String("password"), data.String("password_confirmation")) {
			return Outcome{Errors: map[string]string{"password": message(req.Locale, "password_confirmation", "The password confirmation does not match.")}}, nil
		}
		email := strings.ToLower(strings.TrimSpace(data.String("email")))
		data["name"] = strings.TrimSpace(data.String("name"))
		data["email"] = email
		if f.config.phone.enabled {
			phone := strings.TrimSpace(data.String("phone"))
			if phone == "" {
				delete(data, "phone")
			} else {
				data["phone"] = phone
			}
		}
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
		if state.Values["phone_verified"] == true {
			delete(data, "phone_challenge_id")
			delete(data, "phone_code")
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

func validateRegister(req *Request, data forms.Data, phone PhoneOption) map[string]string {
	validation := map[string]string{}
	for _, key := range []string{"name", "email", "password", "password_confirmation"} {
		if strings.TrimSpace(data.String(key)) == "" {
			validation[key] = message(req.Locale, "required", "This field is required.")
		}
	}
	if phone.enabled && phone.required && strings.TrimSpace(data.String("phone")) == "" {
		validation["phone"] = message(req.Locale, "required", "This field is required.")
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
		ip = clientIP(r)
	}
	if _, err := rate.Attempt(r, prefix+":ip:"+ip, l); err != nil {
		return err
	}
	if target != "" {
		sum := sha256.Sum256([]byte(target))
		if _, err := rate.Attempt(r, prefix+":target:"+hex.EncodeToString(sum[:]), l); err != nil {
			return err
		}
	}
	return nil
}
