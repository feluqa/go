package auth

import "testing"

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
	if !ok || identity["kind"] != "text" || identity["name"] != "phone" {
		t.Fatalf("phone login field = %#v", children[0])
	}
	if err := c.Disable("missing"); err == nil {
		t.Fatal("Disable accepted unknown ID")
	}
	if err := c.Replace("missing", &builtinFlow{id: "missing"}); err == nil {
		t.Fatal("Replace accepted unknown ID")
	}
}
