package admin_test

import (
	"net/url"
	"testing"

	"go.feluqa.numerimondes.com/panels/admin"
)

// A polled stat whose value answers a StatResult sends the fresh sparkline
// and description on render and on each poll.
func TestAStatResultRefreshesTheSparklineOnPoll(t *testing.T) {
	var history []float64
	panel := &admin.Panel{Prefix: "/admin", AllowGuests: true, Pages: []*admin.Page{{
		Path: "stats", Title: "Stats",
		View: func(s *admin.S, _ *admin.PageCtx) (admin.Node, error) {
			return s.Stat("Load").Sparkline([]float64{0}).Description("static").Poll(5).
				Value(func(*admin.Ctx, map[string]any) (any, error) {
					history = append(history, float64(len(history)+1))

					return admin.StatResult{Value: len(history), Sparkline: history, Description: "live"}, nil
				}), nil
		},
	}}}
	client := install(t, panel)

	inertiaGet(client, "/admin/stats").AssertOK().AssertSee(`"sparkline":[1]`).AssertSee(`"description":"live"`)
	client.GetJSON("/admin/stats/data/"+url.PathEscape("Load")).AssertOK().
		AssertJSONPath("data.value", float64(len(history))).AssertJSONPath("data.description", "live").
		AssertJSONPath("data.sparkline.0", float64(1))
	if len(history) < 2 {
		t.Fatalf("the poll did not resolve the value again")
	}
}
