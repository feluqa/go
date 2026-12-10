package tables

import "testing"

func TestProjectRowsOnlyIncludesDeclaredValues(t *testing.T) {
	rows := []Row{{"id": 4, "name": "Ada", "hidden": "secret", "team": "Blue"}}
	projected := ProjectRows(rows, RowProjection{
		Key: "id", Group: "team",
		Columns:  []ProjectionColumn{{Name: "name", Resolve: func(row Row) any { return row["name"] }}},
		Metadata: []ProjectionColumn{{Name: "name", Tooltip: func(Row) any { return "Person" }}},
	})
	if len(projected) != 1 || projected[0]["id"] != 4 || projected[0]["_key"] != 4 || projected[0]["name"] != "Ada" || projected[0]["team"] != "Blue" {
		t.Fatalf("unexpected projected row: %#v", projected)
	}
	if _, exists := projected[0]["hidden"]; exists {
		t.Fatalf("undeclared value leaked: %#v", projected[0])
	}
	if projected[0]["_tooltips"].(map[string]any)["name"] != "Person" {
		t.Fatalf("tooltip not projected: %#v", projected[0])
	}
}

func TestProjectRowsResolvesLinksAndRecordURLs(t *testing.T) {
	projected := ProjectRows([]Row{{"id": 3}}, RowProjection{
		Key:       "id",
		Columns:   []ProjectionColumn{{Name: "label", Link: func(Row) any { return "linked" }}},
		RecordURL: func(Row) string { return "/records/3" },
	})
	if projected[0]["label"] != "linked" || projected[0]["_recordUrl"] != "/records/3" {
		t.Fatalf("unexpected row: %#v", projected[0])
	}
}
