package page

import "go.feluqa.numerimondes.com/panel/request"
import (
	"encoding/json"
	"go.feluqa.numerimondes.com/schemas"
	"strings"
	"testing"
)

func TestAnAlertCanHideOnFormState(t *testing.T) {
	ctx := request.NewCtx(nil)
	alert := NewPageBuilder(ctx).DisplayAlert("Scheduled posts go out at 9:00").Color("warning").HiddenIf(schemas.CondNeq("status", "scheduled"))
	wired, err := alert.Wire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(wired)
	if !strings.Contains(string(encoded), `"meta":{"hiddenIf":`) {
		t.Fatalf("hiddenIf missing from the wire: %s", encoded)
	}
	plain, _ := NewPageBuilder(ctx).DisplayAlert("Hi").Wire(ctx)
	encoded, _ = json.Marshal(plain)
	if !strings.Contains(string(encoded), `"meta":{}`) {
		t.Fatalf("a plain alert keeps empty meta: %s", encoded)
	}
}
