package panel

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	authpkg "go.feluqa.numerimondes.com/auth"
	"go.feluqa.numerimondes.com/forms"
	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func (p *Panel) authRoute(r *web.Request, path string) *web.Response {
	if p.authConfig == nil {
		return nil
	}
	if p.hasPhoneVerification() && path == "verify-phone" {
		return p.phoneVerificationRoute(r)
	}
	flow := p.authFlow(path)
	if flow == nil {
		return nil
	}
	flowValues, _ := matchPath(flow.Path(), path)
	if flow.ID() == "verify-email" && flowValues == nil {
		flowValues, _ = matchPath("/verify-email/{id}/{hash}", path)
	}
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		if flow.ID() == "register" && r.URL.Query().Get("change-phone") == "1" && r.HasSession() {
			r.Session().Forget(p.pendingPhoneKey())
		}
		if flow.ID() == "verify-email" && flowValues["id"] != "" && flowValues["hash"] != "" {
			locale := p.currentLocale(r, p.user(r))
			request := &authpkg.Request{Context: r.Context(), Web: r, FlowID: flow.ID(), IP: r.IP(), Locale: locale, Values: authValues(r, flowValues)}
			out, err := flow.Submit(request, forms.Data{})
			if err != nil {
				return web.Fail(err)
			}
			if out.Status != "" && r.HasSession() {
				inertia.Flash(r, "status", out.Status)
			}
			return redirectVisit(p.authRedirect(out.Redirect))
		}
		if p.user(r) != nil && (flow.ID() == "login" || flow.ID() == "register" || flow.ID() == "forgot-password") {
			return redirectVisit(p.prefix() + "/")
		}
		locale := p.currentLocale(r, p.user(r))
		values := authValues(r, flowValues)
		request := &authpkg.Request{Context: r.Context(), Web: r, FlowID: flow.ID(), IP: r.IP(), Locale: locale, Values: values}
		links := []map[string]string{}
		linkIDs := map[string][]string{"login": {"register", "forgot-password"}, "register": {"login"}, "forgot-password": {"login"}, "reset-password": {"login"}}
		allowedLinks := map[string]bool{}
		for _, id := range linkIDs[flow.ID()] {
			allowedLinks[id] = true
		}
		for _, other := range p.authConfig.Flows() {
			if other.ID() == flow.ID() || !allowedLinks[other.ID()] {
				continue
			}
			links = append(links, map[string]string{"flow": other.ID(), "href": p.pageURL(other.Path()), "label": authpkg.FlowTitle(locale, other.ID())})
		}
		props := inertia.Props{
			"flow":   map[string]any{"id": flow.ID(), "title": authpkg.FlowTitle(locale, flow.ID()), "action": p.pageURL(path), "method": "post"},
			"schema": flow.Schema(request), "links": links, "status": r.URL.Query().Get("status"),
		}
		return inertia.Render(flow.Component(), props)
	case http.MethodPost:
		body := p.readInput(r)
		data := forms.Data{}
		for key, value := range body {
			data[key] = value
		}
		locale := p.currentLocale(r, p.user(r))
		request := &authpkg.Request{Context: r.Context(), Web: r, FlowID: flow.ID(), IP: r.IP(), Locale: locale, Values: authValues(r, flowValues)}
		out, err := flow.Submit(request, data)
		if err != nil {
			return web.Fail(err)
		}
		if out.Verify != nil {
			if err := p.storePendingPhoneRegistration(r, data, out.Verify); err != nil {
				return web.Fail(err)
			}
			return redirectVisit(p.pageURL("/verify-phone"))
		}
		if len(out.Errors) > 0 {
			errors := forms.ValidationErrors{}
			for field, message := range out.Errors {
				errors[field] = []string{message}
			}
			flashErrors(r, errors)
			return backTo(r, p.pageURL(path))
		}
		if out.Status != "" && r.HasSession() {
			inertia.Flash(r, "status", out.Status)
		}
		if out.Intended {
			return auth.RedirectIntended(p.prefix() + "/")
		}
		redirectPath := out.Redirect
		if redirectPath == "" && out.Status != "" {
			redirectPath = flow.Path()
		}
		redirect := p.authRedirect(redirectPath)
		if out.Status != "" && redirect != "" {
			separator := "?"
			if strings.Contains(redirect, "?") {
				separator = "&"
			}
			redirect += separator + "status=" + url.QueryEscape(out.Status)
		}
		return redirectVisit(redirect)
	default:
		return web.Abort(http.StatusMethodNotAllowed)
	}
}

func (p *Panel) authFlow(path string) authpkg.Flow {
	for _, flow := range p.authConfig.Flows() {
		if _, ok := matchPath(flow.Path(), path); ok {
			return flow
		}
		if flow.ID() == "verify-email" {
			if _, ok := matchPath("/verify-email/{id}/{hash}", path); ok {
				return flow
			}
		}
	}
	return nil
}

func authValues(r *web.Request, pathValues map[string]string) map[string]string {
	values := map[string]string{}
	for key, value := range pathValues {
		values[key] = value
	}
	for key, items := range r.URL.Query() {
		if _, routeValue := values[key]; !routeValue && len(items) > 0 {
			values[key] = items[len(items)-1]
		}
	}
	if token := r.PathValue("token"); token != "" && values["token"] == "" {
		values["token"] = token
	}
	return values
}

func (p *Panel) authRedirect(path string) string {
	if path == "" || path == "/" {
		return p.prefix() + "/"
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if path == p.prefix() || strings.HasPrefix(path, p.prefix()+"/") {
		return path
	}
	return p.prefix() + "/" + strings.TrimLeft(path, "/")
}

const phoneContinuationTTL = authpkg.ChallengeTTL

type pendingPhoneRegistration struct {
	Values    string
	ExpiresAt time.Time
}

func (p *Panel) hasPhoneVerification() bool {
	if p.authConfig == nil {
		return false
	}
	for _, step := range p.authConfig.Steps() {
		if step.ID() == "auth.phone-verification" {
			return true
		}
	}
	return false
}

func (p *Panel) pendingPhoneKey() string { return "feluqa.auth.phone." + p.id() }

func (p *Panel) storePendingPhoneRegistration(r *web.Request, data forms.Data, verify *authpkg.Verification) error {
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

func (p *Panel) pendingPhoneRegistration(r *web.Request) (map[string]string, error) {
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

func (p *Panel) phoneVerificationRoute(r *web.Request) *web.Response {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		values, err := p.pendingPhoneRegistration(r)
		if err != nil {
			return web.Fail(err)
		}
		if values == nil {
			return redirectVisit(p.pageURL("/register"))
		}
		resendIn := 0
		if timestamp, parseErr := strconv.ParseInt(values["phone_resend_at"], 10, 64); parseErr == nil {
			if remaining := time.Until(time.Unix(timestamp, 0)).Seconds(); remaining > 0 {
				resendIn = int(math.Ceil(remaining))
			}
		}
		return inertia.Render("feluqa/auth/VerifyPhone", inertia.Props{
			"flow":   map[string]any{"id": "verify-phone", "title": "verify-phone", "action": p.pageURL("/verify-phone"), "method": "post"},
			"schema": forms.Schema{Kind: "form", Name: "verify-phone", Meta: map[string]any{}, Options: map[string]any{"name": "verify-phone", "children": []any{}}},
			"links": []map[string]string{
				{"flow": "resend", "href": p.pageURL("/verify-phone"), "label": "Resend code"},
				{"flow": "change-phone", "href": p.pageURL("/register") + "?change-phone=1", "label": "Change phone"},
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
			return redirectVisit(p.pageURL("/register"))
		}
		body := p.readInput(r)
		if body["intent"] == "resend" {
			request := &authpkg.Request{Context: r.Context(), Web: r, FlowID: "register", IP: r.IP(), Locale: p.currentLocale(r, p.user(r))}
			state := &authpkg.State{Values: map[string]any{"phone": values["phone"]}}
			out, handled, err := p.authConfig.RunSteps(request, state)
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
			return redirectVisit(p.pageURL("/verify-phone"))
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
		request := &authpkg.Request{Context: r.Context(), Web: r, FlowID: "register", IP: r.IP(), Locale: p.currentLocale(r, p.user(r))}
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
			flashErrors(r, fields)
			return backTo(r, p.pageURL("/verify-phone"))
		}
		if out.Verify != nil {
			return web.Fail(errors.New("panel: phone verification unexpectedly started another challenge"))
		}
		r.Session().Forget(p.pendingPhoneKey())
		return redirectVisit(p.authRedirect(out.Redirect))
	default:
		return web.Abort(http.StatusMethodNotAllowed)
	}
}

func (p *Panel) registrationFlow() authpkg.Flow {
	if p.authConfig == nil {
		return nil
	}
	for _, flow := range p.authConfig.Flows() {
		if flow.ID() == "register" {
			return flow
		}
	}
	return nil
}
