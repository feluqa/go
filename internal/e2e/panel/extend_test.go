package panel_test

import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import (
	"errors"
	"go.feluqa.numerimondes.com/panel/request"
	"net/http"
	"strings"
	"testing"

	panelpkg "go.feluqa.numerimondes.com/panel"
	"go.laravel.com/web"
)

// shop is a package that brings a page and a gate, as the cms does.
type shop struct{ calls int }

func (s *shop) ExtendPanel(p *panelpkg.Panel) error {
	s.calls++
	p.Pages = append(p.Pages, &pagebuilder.Page{Path: "orders", Title: "Orders", View: view("orders")})
	p.Gates = append(p.Gates, func(_ *web.Request, user any) error {
		if user == "banned" {
			return &request.HTTPError{Status: http.StatusForbidden, Message: "No shop access."}
		}

		return nil
	})

	return nil
}

type brokenPackage struct{}

func (brokenPackage) ExtendPanel(*panelpkg.Panel) error { return errors.New("no database") }

// headerUser reads the signed-in user from X-User, a guest without it.
func headerUser(r *web.Request) any {
	if name := r.Header.Get("X-User"); name != "" {
		return name
	}

	return nil
}

func gatedPanel(pkg panelpkg.Package) *panelpkg.Panel {
	return &panelpkg.Panel{
		Prefix:      "/panel",
		AllowGuests: true,
		User:        headerUser,
		Pages:       []*pagebuilder.Page{{Path: "posts", Title: "Posts", View: view("posts")}},
		Packages:    []panelpkg.Package{pkg},
	}
}

func TestAPackageExtendsThePanelOnce(t *testing.T) {
	pkg := &shop{}
	panel := gatedPanel(pkg)
	client := install(t, panel)

	inertiaGet(client, "/panel/orders").AssertOK().AssertSee("orders")
	inertiaGet(client, "/panel/posts").AssertOK().AssertSee("posts")
	panelpkg.New(panel)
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

	inertiaGet(banned, "/panel/posts").AssertForbidden().
		AssertInertia("feluqa/panel/ErrorPage").AssertProp("layout", "center").AssertProp("feluqa.nav", []any{})
	banned.GetJSON("/panel/posts/data/nowhere").AssertForbidden().AssertJSONPath("message", "No shop access.")
	inertiaGet(client.WithHeader("X-User", "ada"), "/panel/orders").AssertOK()
	inertiaGet(client, "/panel/orders").AssertOK()
}

func TestARefusedUserCanSignOut(t *testing.T) {
	client := install(t, gatedPanel(&shop{})).WithHeader("X-User", "banned").WithoutRedirects()

	res := client.WithHeader("X-Inertia", "true").Post("/panel/logout", nil)
	if res.Status != http.StatusFound && res.Status != http.StatusSeeOther {
		t.Fatalf("logout answered %d, want a redirect", res.Status)
	}
}

func TestHostGatesRunWithoutPackages(t *testing.T) {
	panel := postsPanel()
	panel.User = headerUser
	panel.Gates = []panelpkg.PanelGate{func(_ *web.Request, user any) error {
		if user != "staff" {
			return errors.New("boom")
		}

		return nil
	}}
	client := install(t, panel)

	inertiaGet(client.WithHeader("X-User", "staff"), "/panel/posts").AssertOK()
	inertiaGet(client.WithHeader("X-User", "eve"), "/panel/posts").AssertStatus(http.StatusInternalServerError)
	if err := panel.Admits(nil, "eve"); err == nil {
		t.Error("Admits let eve in")
	}
}
