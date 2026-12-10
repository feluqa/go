package panel

import (
	"errors"
	"fmt"
	"go.feluqa.numerimondes.com/panel/internal/delivery"
	"go.feluqa.numerimondes.com/panel/request"
	"go.laravel.com/auth"
	"go.laravel.com/web"
	"net/http"
	"reflect"
)

// Package is a library that brings its own part of an panel panel, such as
// the cms: its pages, field kinds, host rules, nav groups, middleware and
// Gates. The host lists it on the panel it builds:
//
//	panel := &panel.Panel{Prefix: "/panel", User: ..., Packages: []panel.Package{site}}
//
// and installs the panel as usual, beside the package's own application part:
//
//	laravel.Options{Packages: []laravel.Package{site, panel.New(panel)}}
//
// panel.New calls ExtendPanel once per panel, in the order of Panel.Packages and
// before the panel's start checks, so a page a package adds is checked like
// the host's own. An error stops the application's start, and every later
// panel.New of the same panel returns it again.
type Package interface {
	ExtendPanel(p *Panel) error
}

// PanelGate decides whether user, the signed-in user Panel.User returned (or the
// user an MCP call acts as), may use the panel at all: nil lets the request
// through. Return an *request.HTTPError or an auth.Denial to refuse with its status
// (403 renders the panel's error page on a visit); any other error fails the
// request. Gates run on every route of the panel except POST logout, so a
// refused user can still sign out; guests never reach them (they go to
// configured login flow, or AllowGuests lets them in).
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
	p.extendErr = p.runPackages()
	return p.extendErr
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
			return fmt.Errorf("panel: Packages[%d] is nil", i)
		}
		if err := pkg.ExtendPanel(p); err != nil {
			return fmt.Errorf("panel: package %T: %w", pkg, err)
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
	user := p.server().User(r)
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
	var httpErr *request.HTTPError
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
		return p.server().RenderErrorPage(r, status, true)
	}

	return delivery.ErrorResponse(err)
}
