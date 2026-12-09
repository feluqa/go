package panel

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// Package is a library that brings its own part of an admin panel, such as
// the cms: its pages, field kinds, host rules, nav groups, middleware and
// Gates. The host lists it on the panel it builds:
//
//	panel := &admin.Panel{Prefix: "/admin", User: ..., Packages: []admin.Package{site}}
//
// and installs the panel as usual, beside the package's own application part:
//
//	laravel.Options{Packages: []laravel.Package{site, admin.New(panel)}}
//
// admin.New calls ExtendPanel once per panel, in the order of Panel.Packages and
// before the panel's start checks, so a page a package adds is checked like
// the host's own. An error stops the application's start, and every later
// admin.New of the same panel returns it again.
type Package interface {
	ExtendPanel(p *Panel) error
}

// PanelGate decides whether user, the signed-in user Panel.User returned (or the
// user an MCP call acts as), may use the panel at all: nil lets the request
// through. Return an *HTTPError or an auth.Denial to refuse with its status
// (403 renders the admin's error page on a visit); any other error fails the
// request. Gates run on every route of the panel except POST logout, so a
// refused user can still sign out; guests never reach them (they go to
// LoginPath, or AllowGuests lets them in).
type PanelGate func(r *web.Request, user any) error

// extend runs the panel's packages once; a failure is kept, so a panel that
// half extended never starts.
func (p *Panel) extend() error {
	if p == nil || p.extended {
		if p != nil {
			return p.extendErr
		}

		return nil
	}
	p.extended = true
	hostPlugins := len(p.ClientPlugins)
	p.extendErr = p.runPackages()
	p.dropPackagePluginsOnHostClient(hostPlugins)

	return p.extendErr
}

// dropPackagePluginsOnHostClient leaves out the ClientPlugins packages added
// when the panel runs on HostClient(): the host's own Vite entry imports the
// package's field clients and blocks, as it imports the admin's. Plugins the
// host set itself stay, so the start check still names that mistake.
func (p *Panel) dropPackagePluginsOnHostClient(hostPlugins int) {
	if !p.Client.IsHost() || len(p.ClientPlugins) <= hostPlugins {
		return
	}
	for _, plugin := range p.ClientPlugins[hostPlugins:] {
		if plugin != nil {
			slog.Info("admin: a package's client plugin is not loaded on a HostClient panel; import it in the host's entry", "panel", p.id(), "plugin", plugin.Namespace)
		}
	}
	p.ClientPlugins = p.ClientPlugins[:hostPlugins:hostPlugins]
}

func (p *Panel) runPackages() error {
	if err := p.runExtendPanels(); err != nil {
		return err
	}

	return p.applyMods()
}

func (p *Panel) runExtendPanels() error {
	p.extending = true
	defer func() { p.extending = false }()
	for i, pkg := range p.Packages {
		if isNilPackage(pkg) {
			return fmt.Errorf("admin: Packages[%d] is nil", i)
		}
		if err := pkg.ExtendPanel(p); err != nil {
			return fmt.Errorf("admin: package %T: %w", pkg, err)
		}
	}

	return nil
}

// isNilPackage is a nil package, also a nil pointer in the interface. A
// nil map or slice package type may work from its zero value, so it is
// left to run.
func isNilPackage(pkg Package) bool {
	if pkg == nil {
		return true
	}
	switch v := reflect.ValueOf(pkg); v.Kind() {
	case reflect.Pointer, reflect.Interface:
		return v.IsNil()
	}

	return false
}

// gate answers a signed-in user the panel's Gates refuse; nil lets the request on.
func (p *Panel) gate(r *web.Request, path string) *web.Response {
	if len(p.Gates) == 0 || (path == "logout" && r.Method == http.MethodPost) {
		return nil
	}
	user := p.user(r)
	if user == nil {
		return nil
	}
	if err := p.Admits(r, user); err != nil {
		return p.gateDenied(r, err)
	}

	return nil
}

// Admits runs the panel's Gates for user: the first refusal, nil when every
// gate passes. The panel's routes and its MCP server call it; a host route
// outside the panel can too.
func (p *Panel) Admits(r *web.Request, user any) error {
	for _, gate := range p.Gates {
		if gate == nil {
			continue
		}
		if err := gate(r, user); err != nil {
			return err
		}
	}

	return nil
}

// gateDenied renders a refusal: the error page on a visit (without the panel's
// nav, which the user may not see), JSON otherwise.
func (p *Panel) gateDenied(r *web.Request, err error) *web.Response {
	status := 0
	var httpErr *HTTPError
	var denial *auth.Denial
	switch {
	case errors.As(err, &httpErr):
		status = httpErr.Status
	case errors.As(err, &denial):
		status = http.StatusForbidden
		if denial.Status != 0 {
			status = denial.Status
		}
	}
	visit := (r.Method == http.MethodGet || r.Method == http.MethodHead) && !r.ExpectsJSON()
	if visit && (status == http.StatusForbidden || status == http.StatusNotFound) {
		return p.renderErrorPage(r, status, true)
	}

	return errorResponse(err)
}
