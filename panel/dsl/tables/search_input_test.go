package tables_test

import tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
import pagebuilder "go.feluqa.numerimondes.com/panel/page"
import "go.feluqa.numerimondes.com/panel/request"
import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestASearchableColumnShowsTheSearchInput(t *testing.T) {
	ctx := request.NewCtx(nil)
	for name, table := range map[string]*tableview.TableBuilder{
		"column only": pagebuilder.NewPageBuilder(ctx).Table("posts").Columns(tableview.Col("title").Searchable(), tableview.Col("views")),
		"both":        pagebuilder.NewPageBuilder(ctx).Table("posts").Searchable("slug").Columns(tableview.Col("title").Searchable()),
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
