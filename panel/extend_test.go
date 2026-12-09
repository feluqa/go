package admin_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
	"go.laravel.com/web"
)

// shop is a package that brings a page and a gate, as the cms does.
type shop struct{ calls int }

func (s *shop) ExtendPanel(p *admin.Panel) error {
	s.calls++
	p.Pages = append(p.Pages, &admin.Page{Path: "orders", Title: "Orders", View: view("orders")})
	p.Gates = append(p.Gates, func(_ *web.Request, user any) error {
		if user == "banned" {
			return &admin.HTTPError{Status: http.StatusForbidden, Message: "No shop access."}
		}

		return nil
	})

	return nil
}

type brokenPackage struct{}

func (brokenPackage) ExtendPanel(*admin.Panel) error { return errors.New("no database") }

// headerUser reads the signed-in user from X-User, a guest without it.
func headerUser(r *web.Request) any {
	if name := r.Header.Get("X-User"); name != "" {
		return name
	}

	return nil
}

func gatedPanel(pkg admin.Package) *admin.Panel {
	return &admin.Panel{
		Prefix:      "/admin",
		AllowGuests: true,
		User:        headerUser,
		Pages:       []*admin.Page{{Path: "posts", Title: "Posts", View: view("posts")}},
		Packages:    []admin.Package{pkg},
	}
}

func TestAPackageExtendsThePanelOnce(t *testing.T) {
	pkg := &shop{}
	panel := gatedPanel(pkg)
	client := install(t, panel)

	inertiaGet(client, "/admin/orders").AssertOK().AssertSee("orders")
	inertiaGet(client, "/admin/posts").AssertOK().AssertSee("posts")
	admin.New(panel)
	if pkg.calls != 1 {
		t.Errorf("ExtendPanel ran %d times, want 1", pkg.calls)
	}
}

func TestAPackageErrorStopsTheApplication(t *testing.T) {
	err := startErr(gatedPanel(brokenPackage{}))
	if err == nil || !strings.Contains(err.Error(), "no database") {
		t.Fatalf("start error = %v", err)
	}
}

func TestAFailedExtensionFailsEveryStart(t *testing.T) {
	panel := gatedPanel(brokenPackage{})
	if err := startErr(panel); err == nil {
		t.Fatal("the first start passed")
	}
	if err := startErr(panel); err == nil || !strings.Contains(err.Error(), "no database") {
		t.Fatalf("a second start of the half-extended panel: %v", err)
	}
}

func TestANilPointerPackageIsAStartError(t *testing.T) {
	err := startErr(gatedPanel((*shop)(nil)))
	if err == nil || !strings.Contains(err.Error(), "Packages[0] is nil") {
		t.Fatalf("start error = %v", err)
	}
}

func TestAPackageGateRefusesASignedInUser(t *testing.T) {
	client := install(t, gatedPanel(&shop{}))
	banned := client.WithHeader("X-User", "banned")

	inertiaGet(banned, "/admin/posts").AssertForbidden().
		AssertInertia("admin/error").AssertProp("layout", "center").AssertProp("feluqa.nav", []any{})
	banned.GetJSON("/admin/posts/data/nowhere").AssertForbidden().AssertJSONPath("message", "No shop access.")
	inertiaGet(client.WithHeader("X-User", "ada"), "/admin/orders").AssertOK()
	inertiaGet(client, "/admin/orders").AssertOK()
}

func TestARefusedUserCanSignOut(t *testing.T) {
	client := install(t, gatedPanel(&shop{})).WithHeader("X-User", "banned").WithoutRedirects()

	res := client.WithHeader("X-Inertia", "true").Post("/admin/logout", nil)
	if res.Status != http.StatusFound && res.Status != http.StatusSeeOther {
		t.Fatalf("logout answered %d, want a redirect", res.Status)
	}
}

func TestHostGatesRunWithoutPackages(t *testing.T) {
	panel := postsPanel()
	panel.User = headerUser
	panel.Gates = []admin.PanelGate{func(_ *web.Request, user any) error {
		if user != "staff" {
			return errors.New("boom")
		}

		return nil
	}}
	client := install(t, panel)

	inertiaGet(client.WithHeader("X-User", "staff"), "/admin/posts").AssertOK()
	inertiaGet(client.WithHeader("X-User", "eve"), "/admin/posts").AssertStatus(http.StatusInternalServerError)
	if err := panel.Admits(nil, "eve"); err == nil {
		t.Error("Admits let eve in")
	}
}
