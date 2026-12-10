package authroutes

import (
	"net/http"
	"net/url"
	"strings"

	authpkg "go.feluqa.numerimondes.com/auth"
	"go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Handler binds authentication flows to one panel's request environment.
type Handler struct {
	Config    *authpkg.Config
	Prefix    string
	PanelID   string
	PageURL   func(string) string
	ReadInput func(*web.Request) map[string]any
	Locale    func(*web.Request) string
	SignedIn  func(*web.Request) bool
}

// Serve handles configured auth paths and returns nil for other paths.
func (p Handler) Serve(r *web.Request, path string) *web.Response {
	if p.Config == nil {
		return nil
	}
	if p.hasPhoneVerification() && path == "verify-phone" {
		return p.phoneVerificationRoute(r)
	}
	flow := p.authFlow(path)
	if flow == nil {
		return nil
	}
	flowValues, _ := httpkit.MatchPath(flow.Path(), path)
	if flow.ID() == "verify-email" && flowValues == nil {
		flowValues, _ = httpkit.MatchPath("/verify-email/{id}/{hash}", path)
	}
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		if flow.ID() == "register" && r.URL.Query().Get("change-phone") == "1" && r.HasSession() {
			r.Session().Forget(p.pendingPhoneKey())
		}
		if flow.ID() == "verify-email" && flowValues["id"] != "" && flowValues["hash"] != "" {
			locale := p.Locale(r)
			request := &authpkg.Request{Context: r.Context(), Web: r, FlowID: flow.ID(), IP: r.IP(), Locale: locale, Values: authValues(r, flowValues)}
			out, err := flow.Submit(request, forms.Data{})
			if err != nil {
				return web.Fail(err)
			}
			if out.Status != "" && r.HasSession() {
				inertia.Flash(r, "status", out.Status)
			}
			return httpkit.RedirectVisit(p.authRedirect(out.Redirect))
		}
		if p.SignedIn(r) && (flow.ID() == "login" || flow.ID() == "register" || flow.ID() == "forgot-password") {
			return httpkit.RedirectVisit(p.Prefix + "/")
		}
		locale := p.Locale(r)
		values := authValues(r, flowValues)
		request := &authpkg.Request{Context: r.Context(), Web: r, FlowID: flow.ID(), IP: r.IP(), Locale: locale, Values: values}
		links := []map[string]string{}
		linkIDs := map[string][]string{"login": {"register", "forgot-password"}, "register": {"login"}, "forgot-password": {"login"}, "reset-password": {"login"}}
		allowedLinks := map[string]bool{}
		for _, id := range linkIDs[flow.ID()] {
			allowedLinks[id] = true
		}
		for _, other := range p.Config.Flows() {
			if other.ID() == flow.ID() || !allowedLinks[other.ID()] {
				continue
			}
			links = append(links, map[string]string{"flow": other.ID(), "href": p.PageURL(other.Path()), "label": authpkg.FlowTitle(locale, other.ID())})
		}
		props := inertia.Props{
			"flow":   map[string]any{"id": flow.ID(), "title": authpkg.FlowTitle(locale, flow.ID()), "action": p.PageURL(path), "method": "post"},
			"schema": flow.Schema(request), "links": links, "status": r.URL.Query().Get("status"),
		}
		return inertia.Render(flow.Component(), props)
	case http.MethodPost:
		body := p.ReadInput(r)
		data := forms.Data{}
		for key, value := range body {
			data[key] = value
		}
		locale := p.Locale(r)
		request := &authpkg.Request{Context: r.Context(), Web: r, FlowID: flow.ID(), IP: r.IP(), Locale: locale, Values: authValues(r, flowValues)}
		out, err := flow.Submit(request, data)
		if err != nil {
			return web.Fail(err)
		}
		if out.Verify != nil {
			if err := p.storePendingPhoneRegistration(r, data, out.Verify); err != nil {
				return web.Fail(err)
			}
			return httpkit.RedirectVisit(p.PageURL("/verify-phone"))
		}
		if len(out.Errors) > 0 {
			errors := forms.ValidationErrors{}
			for field, message := range out.Errors {
				errors[field] = []string{message}
			}
			httpkit.FlashErrors(r, errors)
			return httpkit.BackTo(r, p.PageURL(path))
		}
		if out.Status != "" && r.HasSession() {
			inertia.Flash(r, "status", out.Status)
		}
		if out.Intended {
			return auth.RedirectIntended(p.Prefix + "/")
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
		return httpkit.RedirectVisit(redirect)
	default:
		return web.Abort(http.StatusMethodNotAllowed)
	}
}

func (p Handler) authFlow(path string) authpkg.Flow {
	for _, flow := range p.Config.Flows() {
		if _, ok := httpkit.MatchPath(flow.Path(), path); ok {
			return flow
		}
		if flow.ID() == "verify-email" {
			if _, ok := httpkit.MatchPath("/verify-email/{id}/{hash}", path); ok {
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

func (p Handler) authRedirect(path string) string {
	if path == "" || path == "/" {
		return p.Prefix + "/"
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if path == p.Prefix || strings.HasPrefix(path, p.Prefix+"/") {
		return path
	}
	return p.Prefix + "/" + strings.TrimLeft(path, "/")
}
