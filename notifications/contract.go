package notifications

import (
	"context"
	"time"

	"go.feluqa.numerimondes.com/support/format"
)

// Link is a link attached to a notification.
type Link struct {
	Label  string `json:"label"`
	URL    string `json:"url"`
	NewTab bool   `json:"newTab,omitempty"`
}

// Data is a notification payload.
type Data struct {
	Title   string `json:"title"`
	Body    string `json:"body,omitempty"`
	Icon    string `json:"icon,omitempty"`
	Color   string `json:"color,omitempty"`
	Actions []Link `json:"actions,omitempty"`
}

// Stored is a decoded notification row.
type Stored struct {
	ID        string
	Data      map[string]any
	ReadAt    *time.Time
	CreatedAt time.Time
}

// Project converts a stored notification to the client payload. Values decoded
// from JSON are checked at runtime so malformed data cannot escape its scalar
// fields or action records.
func Project(row Stored) map[string]any {
	text := func(value any) string {
		text, ok := format.ScalarString(value)
		if !ok {
			return ""
		}
		return text
	}
	optional := func(value any) any {
		if value == nil {
			return nil
		}
		return text(value)
	}
	links := []any{}
	if values, ok := row.Data["actions"].([]any); ok {
		for _, value := range values {
			action, ok := value.(map[string]any)
			if !ok {
				continue
			}
			link := map[string]any{"label": text(action["label"]), "url": text(action["url"])}
			if action["newTab"] == true {
				link["newTab"] = true
			}
			links = append(links, link)
		}
	}
	isoTime := func(value *time.Time) any {
		if value == nil || value.IsZero() {
			return nil
		}
		return value.UTC().Format("2006-01-02T15:04:05+00:00")
	}

	return map[string]any{
		"id": row.ID, "title": text(row.Data["title"]),
		"body": optional(row.Data["body"]), "icon": optional(row.Data["icon"]),
		"color": optional(row.Data["color"]), "actions": links,
		"readAt": isoTime(row.ReadAt), "createdAt": isoTime(&row.CreatedAt),
	}
}

// Store keeps notifications scoped to a user.
type Store interface {
	List(ctx context.Context, user any, limit int) ([]Stored, error)
	UnreadCount(ctx context.Context, user any) (int, error)
	MarkRead(ctx context.Context, user any, id string) (bool, error)
	Delete(ctx context.Context, user any, id string) (bool, error)
	DeleteAll(ctx context.Context, user any) error
	Send(ctx context.Context, users []any, data Data) error
}
