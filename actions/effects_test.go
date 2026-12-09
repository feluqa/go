package actions

import (
	"encoding/json"
	"testing"
)

func TestEffectsPreserveCallOrderAndWireShape(t *testing.T) {
	var outcome Outcome = NewEffects().Notify("Saved.").RefreshTable("posts").Redirect("/posts")
	effects := outcome.(*Effects)
	want := `[{"kind":"notify","level":"success","message":"Saved."},{"kind":"refreshTable","table":"posts"},{"kind":"redirect","href":"/posts"}]`
	raw, err := json.Marshal(effects.SchemaValue())
	if err != nil || string(raw) != want {
		t.Fatalf("effects = %s, %v; want %s", raw, err, want)
	}
}
