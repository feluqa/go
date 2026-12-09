package panel

import (
	"net/http"
	"net/url"
	"strings"

	authpkg "go.feluqa.numerimondes.com/auth"
	"go.feluqa.numerimondes.com/forms"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func (p *Panel) authRoute(r *web.Request, path string) *web.Response {
	if p.authConfig == nil {
		return nil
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
