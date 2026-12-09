package notifications

import (
	"context"
	"time"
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

// Store keeps notifications scoped to a user.
type Store interface {
	List(ctx context.Context, user any, limit int) ([]Stored, error)
	UnreadCount(ctx context.Context, user any) (int, error)
	MarkRead(ctx context.Context, user any, id string) (bool, error)
	Delete(ctx context.Context, user any, id string) (bool, error)
	DeleteAll(ctx context.Context, user any) error
	Send(ctx context.Context, users []any, data Data) error
}
