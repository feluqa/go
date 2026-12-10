package notifications

import (
	"reflect"
	"testing"
	"time"
)

func TestProjectStoredNotification(t *testing.T) {
	created := time.Date(2026, time.December, 10, 12, 30, 0, 0, time.FixedZone("test", 3600))
	read := created.Add(time.Minute)
	got := Project(Stored{
		ID:        "notice-1",
		Data:      map[string]any{"title": "Saved", "body": "Done", "icon": 7, "color": nil, "actions": []any{map[string]any{"label": "Open", "url": "/items/1", "newTab": true}, "bad"}},
		ReadAt:    &read,
		CreatedAt: created,
	})
	want := map[string]any{
		"id": "notice-1", "title": "Saved", "body": "Done", "icon": "7", "color": nil,
		"actions": []any{map[string]any{"label": "Open", "url": "/items/1", "newTab": true}},
		"readAt":  "2026-12-10T11:31:00+00:00", "createdAt": "2026-12-10T11:30:00+00:00",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Project() = %#v, want %#v", got, want)
	}
}
