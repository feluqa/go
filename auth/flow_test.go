package auth

import (
	"strings"
	"testing"

	"go.feluqa.numerimondes.com/forms"
)

type testStep struct{ ran bool }

func (s *testStep) ID() string             { return "test" }
func (s *testStep) Needed(r *Request) bool { return r.FlowID == "register" }
func (s *testStep) Run(_ *Request, state *State) (Outcome, error) {
	s.ran = true
	state.Values["step"] = true
	return Outcome{Redirect: "/verify-phone"}, nil
}

func TestDefaultsAndUnknownFlowMutations(t *testing.T) {
	c := New()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(c.Flows()) != 5 {
		t.Fatalf("default flow count = %d", len(c.Flows()))
	}
	for _, id := range []string{"login", "register", "forgot-password", "reset-password", "verify-email"} {
		found := false
		for _, f := range c.Flows() {
			if f.ID() == id {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing default %s", id)
		}
	}
	login := c.Flows()[0]
	if login.Component() != "feluqa/auth/Login" {
		t.Fatalf("login component = %q", login.Component())
	}
	if schema := login.Schema(nil); schema.Kind != "form" || schema.Name != "login" {
		t.Fatalf("login schema = %#v", schema)
	}
	c.LoginWith("phone")
	children, ok := login.Schema(nil).Options["children"].([]any)
	if !ok || len(children) != 2 {
		t.Fatalf("phone login fields = %#v", login.Schema(nil).Options["children"])
	}
	identity, ok := children[0].(map[string]any)
	if !ok || identity["kind"] != "tel" || identity["name"] != "phone" {
		t.Fatalf("phone login field = %#v", children[0])
	}
	if err := c.Disable("missing"); err == nil {
		t.Fatal("Disable accepted unknown ID")
	}
	if err := c.Replace("missing", &builtinFlow{id: "missing"}); err == nil {
		t.Fatal("Replace accepted unknown ID")
	}
	step := &testStep{}
	c.With(step)
	out, handled, err := c.RunSteps(&Request{FlowID: "register"}, &State{Values: map[string]any{"email": "e"}})
	if err != nil || !handled || out.Redirect != "/verify-phone" || !step.ran {
		t.Fatalf("step pipeline = %#v, %v, %v", out, handled, err)
	}
}

func TestRegisterValidationOnlyReturnsFieldErrorsWithoutEchoingInput(t *testing.T) {
	input := forms.Data{
		"name":                  "Sensitive Person",
		"email":                 "private-account@example.test",
		"password":              "short",
		"password_confirmation": "different",
		"account_exists":        "true",
	}
	errors := validateRegister(&Request{Locale: "en"}, input, Phone())
	if len(errors) == 0 {
		t.Fatal("invalid registration input produced no validation errors")
	}
	for field, message := range errors {
		if field != "email" && field != "password" {
			t.Errorf("unexpected validation field %q", field)
		}
		for _, secret := range []string{"Sensitive Person", "private-account@example.test", "true"} {
			if strings.Contains(message, secret) {
				t.Errorf("validation for %s echoed submitted value %q: %q", field, secret, message)
			}
		}
	}
}
