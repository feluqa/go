package tables

import "testing"

func TestRequestWindow(t *testing.T) {
	page, perPage := RequestWindow(map[string]any{"page": "3", "perPage": 50}, 25, []int{10, 50})
	if page != 3 || perPage != 50 {
		t.Fatalf("got (%d, %d), want (3, 50)", page, perPage)
	}
	page, perPage = RequestWindow(map[string]any{"page": "0", "perPage": 99}, 25, []int{10, 50})
	if page != 1 || perPage != 25 {
		t.Fatalf("got (%d, %d), want (1, 25)", page, perPage)
	}
}

func TestRequestedSort(t *testing.T) {
	field, direction := RequestedSort(map[string]any{"sort": "name", "dir": "desc"}, "id", []string{"name"})
	if field != "name" || direction != "desc" {
		t.Fatalf("got (%q, %q), want (name, desc)", field, direction)
	}
	field, _ = RequestedSort(map[string]any{"sort": "secret"}, "id", []string{"name"})
	if field != "" {
		t.Fatalf("unlisted sort accepted: %q", field)
	}
}
