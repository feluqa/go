package authroutes

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	authpkg "go.feluqa.numerimondes.com/auth"
	"go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"
	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const phoneContinuationTTL = authpkg.ChallengeTTL

type pendingPhoneRegistration struct {
	Values    string
	ExpiresAt time.Time
}

func (p Handler) hasPhoneVerification() bool {
	if p.Config == nil {
		return false
	}
	for _, step := range p.Config.Steps() {
		if step.ID() == "auth.phone-verification" {
			return true
		}
	}
	return false
}

func (p Handler) pendingPhoneKey() string { return "feluqa.auth.phone." + p.PanelID }

func (p Handler) storePendingPhoneRegistration(r *web.Request, data forms.Data, verify *authpkg.Verification) error {
	if !r.HasSession() {
		return errors.New("panel: phone verification requires a session")
	}
	values := make(map[string]string, len(data)+1)
	for _, key := range []string{"name", "email", "phone", "password", "password_confirmation"} {
		if value := data.String(key); value != "" {
			values[key] = value
		}
	}
	values["phone_challenge_id"] = verify.ChallengeID
	values["phone_resend_at"] = strconv.FormatInt(time.Now().Add(time.Duration(verify.ResendIn)*time.Second).Unix(), 10)
	encoded, err := crypt.Encrypt(r, values)
	if err != nil {
		return fmt.Errorf("panel: encrypt pending registration: %w", err)
	}
	r.Session().Put(p.pendingPhoneKey(), pendingPhoneRegistration{Values: encoded, ExpiresAt: time.Now().Add(phoneContinuationTTL)})
	return nil
}

func (p Handler) pendingPhoneRegistration(r *web.Request) (map[string]string, error) {
	if !r.HasSession() {
		return nil, errors.New("panel: phone verification requires a session")
	}
	pending, ok := r.Session().Value[pendingPhoneRegistration](p.pendingPhoneKey())
	if !ok || time.Now().After(pending.ExpiresAt) {
		r.Session().Forget(p.pendingPhoneKey())
		return nil, nil
	}
	values, err := crypt.Decrypt[map[string]string](r, pending.Values)
	if err != nil {
		r.Session().Forget(p.pendingPhoneKey())
		return nil, fmt.Errorf("panel: decrypt pending registration: %w", err)
	}
	return values, nil
}

func (p Handler) phoneVerificationRoute(r *web.Request) *web.Response {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		values, err := p.pendingPhoneRegistration(r)
		if err != nil {
			return web.Fail(err)
		}
		if values == nil {
			return httpkit.RedirectVisit(p.PageURL("/register"))
		}
		resendIn := 0
		if timestamp, parseErr := strconv.ParseInt(values["phone_resend_at"], 10, 64); parseErr == nil {
			if remaining := time.Until(time.Unix(timestamp, 0)).Seconds(); remaining > 0 {
				resendIn = int(math.Ceil(remaining))
			}
		}
		return inertia.Render("feluqa/auth/VerifyPhone", inertia.Props{
			"flow":   map[string]any{"id": "verify-phone", "title": "verify-phone", "action": p.PageURL("/verify-phone"), "method": "post"},
			"schema": forms.Schema{Kind: "form", Name: "verify-phone", Meta: map[string]any{}, Options: map[string]any{"name": "verify-phone", "children": []any{}}},
			"links": []map[string]string{
				{"flow": "resend", "href": p.PageURL("/verify-phone"), "label": "Resend code"},
				{"flow": "change-phone", "href": p.PageURL("/register") + "?change-phone=1", "label": "Change phone"},
			},
			"status": r.URL.Query().Get("status"),
			"verify": map[string]any{"channel": "sms", "target": values["phone"], "resendIn": resendIn},
		})
	case http.MethodPost:
		values, err := p.pendingPhoneRegistration(r)
		if err != nil {
			return web.Fail(err)
		}
		if values == nil {
			return httpkit.RedirectVisit(p.PageURL("/register"))
		}
		body := p.ReadInput(r)
		if body["intent"] == "resend" {
			request := &authpkg.Request{Context: r.Context(), Web: r, FlowID: "register", IP: r.IP(), Locale: p.Locale(r)}
			state := &authpkg.State{Values: map[string]any{"phone": values["phone"]}}
			out, handled, err := p.Config.RunSteps(request, state)
			if err != nil {
				return web.Fail(err)
			}
			if !handled || out.Verify == nil {
				return web.Fail(errors.New("panel: phone verifier did not start a challenge"))
			}
			data := forms.Data{}
			for key, value := range values {
				if key != "phone_challenge_id" {
					data[key] = value
				}
			}
			if err := p.storePendingPhoneRegistration(r, data, out.Verify); err != nil {
				return web.Fail(err)
			}
			return httpkit.RedirectVisit(p.PageURL("/verify-phone"))
		}
		flow := p.registrationFlow()
		if flow == nil {
			return web.Abort(http.StatusNotFound)
		}
		data := forms.Data{}
		for key, value := range values {
			if key != "phone_resend_at" {
				data[key] = value
			}
		}
		data["phone_code"] = body["code"]
		request := &authpkg.Request{Context: r.Context(), Web: r, FlowID: "register", IP: r.IP(), Locale: p.Locale(r)}
		out, err := flow.Submit(request, data)
		if err != nil {
			return web.Fail(err)
		}
		if len(out.Errors) > 0 {
			fields := forms.ValidationErrors{}
			for field, message := range out.Errors {
				if field == "phone_code" {
					field = "code"
				}
				fields[field] = []string{message}
			}
			httpkit.FlashErrors(r, fields)
			return httpkit.BackTo(r, p.PageURL("/verify-phone"))
		}
		if out.Verify != nil {
			return web.Fail(errors.New("panel: phone verification unexpectedly started another challenge"))
		}
		r.Session().Forget(p.pendingPhoneKey())
		return httpkit.RedirectVisit(p.authRedirect(out.Redirect))
	default:
		return web.Abort(http.StatusMethodNotAllowed)
	}
}

func (p Handler) registrationFlow() authpkg.Flow {
	if p.Config == nil {
		return nil
	}
	for _, flow := range p.Config.Flows() {
		if flow.ID() == "register" {
			return flow
		}
	}
	return nil
}
