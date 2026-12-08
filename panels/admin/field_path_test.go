package admin_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
)

// Two repeaters with a same-named field each answer for their own field:
// the client names a row field by its path, row index left out.
func TestAFieldEndpointFindsARepeaterRowFieldByItsPath(t *testing.T) {
	options := func(labels ...string) admin.OptionsSearch {
		return func(*admin.Ctx, admin.Lookup) ([]admin.Choice, error) {
			out := []admin.Choice{}
			for i, l := range labels {
				out = append(out, admin.Opt(i+1, l))
			}

			return out, nil
		}
	}
	panel := &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{{
		Path: "post", Title: "Post",
		View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			return s.Form("post",
				s.Select("products").Search(options("top")),
				s.Section(
					s.Repeater("grid").Fields(s.Select("products").Search(options("phone"))),
				),
				s.Repeater("extras").Fields(
					s.Select("products").Search(options("case")),
					s.Repeater("nested").Fields(s.Select("products").Search(options("cable"))),
				),
			), nil
		},
	}}}
	client := install(t, panel)
	for field, want := range map[string]string{
		"products":                    "top",
		"grid.products":               "phone",
		"extras.products":             "case",
		"extras.nested.products":      "cable",
		"extras.missing":              "",
		"products.not.a.real.path.at": "",
	} {
		req := httptest.NewRequest(http.MethodPost, "/admin/post/select-options/"+field, strings.NewReader(`{"search":""}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		res := client.WithoutRedirects().Do(req)
		if want == "" {
			if res.Status != http.StatusNotFound {
				t.Errorf("%s: %d, want 404", field, res.Status)
			}

			continue
		}
		var body struct {
			Options []struct{ Label string } `json:"options"`
		}
		if err := json.Unmarshal([]byte(res.Body), &body); err != nil || len(body.Options) != 1 || body.Options[0].Label != want {
			t.Errorf("%s: %d %s, want %s", field, res.Status, res.Body, want)
		}
	}
}
