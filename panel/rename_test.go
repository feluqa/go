package panel

import "testing"

func TestRenameMovesAFieldToAnotherKey(t *testing.T) {
	s := NewPageBuilder(NewCtx(nil))
	field := Rename(s.Text("title").Label("Title").Translatable().Required(), "block_1_title")
	if field.FieldName() != "block_1_title" {
		t.Fatalf("name = %q", field.FieldName())
	}
	text := field.(*TextField)
	if text.LabelText() != "Title" || !text.IsTranslatable() || len(text.RuleList()) == 0 {
		t.Fatal("Rename dropped the field's options or rules")
	}
	keyed := FieldsByKey([]any{field}, "")
	if _, ok := keyed["block_1_title"]; !ok {
		t.Fatalf("the form keys the field by its prior name: %v", keyed)
	}
}

func TestTranslatableFlagIsAContainersOwnSetting(t *testing.T) {
	s := NewPageBuilder(NewCtx(nil))
	rows := s.Repeater("items").Fields(s.Text("q")).Translatable()
	if rows.IsTranslatable() {
		t.Fatal("a container reports per-locale values")
	}
	if !rows.TranslatableFlag() {
		t.Fatal("the container's own flag is lost")
	}
	if s.Text("plain").TranslatableFlag() {
		t.Fatal("an untranslatable field reports the flag")
	}
}
