package panel

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestASearchableColumnShowsTheSearchInput(t *testing.T) {
	ctx := NewCtx(nil)
	for name, table := range map[string]*TableBuilder{
		"column only": NewPageBuilder(ctx).Table("posts").Columns(Col("title").Searchable(), Col("views")),
		"both":        NewPageBuilder(ctx).Table("posts").Searchable("slug").Columns(Col("title").Searchable()),
	} {
		wired, err := table.Wire(ctx)
		if err != nil {
			t.Fatal(err)
		}
		encoded, _ := json.Marshal(wired)
		var node struct {
			Options struct {
				Searchable []string `json:"searchable"`
			} `json:"options"`
		}
		_ = json.Unmarshal(encoded, &node)
		want := map[string][]string{"column only": {"title"}, "both": {"slug", "title"}}[name]
		if !reflect.DeepEqual(node.Options.Searchable, want) {
			t.Errorf("%s: searchable = %v, want %v", name, node.Options.Searchable, want)
		}
	}
}
