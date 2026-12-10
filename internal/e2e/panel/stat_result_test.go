package panel_test

import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/dsl/wire"
import "go.feluqa.numerimondes.com/panel/request"
import (
	"net/url"
	"testing"

	panelpkg "go.feluqa.numerimondes.com/panel"
	widgetspkg "go.feluqa.numerimondes.com/widgets"
)

// A polled stat whose value answers a StatResult sends the fresh sparkline
// and description on render and on each poll.
func TestAStatResultRefreshesTheSparklineOnPoll(t *testing.T) {
	var history []float64
	panel := &panelpkg.Panel{Prefix: "/panel", AllowGuests: true, Pages: []*pagebuilder.Page{{
		Path: "stats", Title: "Stats",
		View: func(s *pagebuilder.PageBuilder, _ *pagebuilder.PageCtx) (wire.Node, error) {
			return s.Stat("Load").Sparkline([]float64{0}).Description("static").Poll(5).
				Value(func(*request.Ctx, map[string]any) (any, error) {
					history = append(history, float64(len(history)+1))

					return widgetspkg.StatResult{Value: len(history), Sparkline: history, Description: "live"}, nil
				}), nil
		},
	}}}
	client := install(t, panel)

	inertiaGet(client, "/panel/stats").AssertOK().AssertSee(`"sparkline":[1]`).AssertSee(`"description":"live"`)
	client.GetJSON("/panel/stats/data/"+url.PathEscape("Load")).AssertOK().
		AssertJSONPath("data.value", float64(len(history))).AssertJSONPath("data.description", "live").
		AssertJSONPath("data.sparkline.0", float64(1))
	if len(history) < 2 {
		t.Fatalf("the poll did not resolve the value again")
	}
}
