package notifications

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/db"
)

// SQLNotifications is the bell's store on Laravel's notifications table, so a Go
// panel and a Laravel app can share one database: same columns, JSON data and
// DatabaseNotification type string.
type SQLNotifications struct {
	// Table defaults to "notifications".
	Table string
	// NotifiableType is notifiable_type; default Laravel's "App\Models\User".
	NotifiableType string
	// KeyOf is a user's notifiable_id; default its "id".
	KeyOf func(user any) any
}

const notificationType = `Illuminate\Notifications\DatabaseNotification`

type notificationRow struct {
	ID        string     `db:"id"`
	Data      string     `db:"data"`
	ReadAt    *time.Time `db:"read_at"`
	CreatedAt time.Time  `db:"created_at"`
}

func (s SQLNotifications) table() string {
	if s.Table != "" {
		return s.Table
	}
	return "notifications"
}

func (s SQLNotifications) morph() string {
	if s.NotifiableType != "" {
		return s.NotifiableType
	}
	return `App\Models\User`
}

func (s SQLNotifications) key(user any) any {
	if s.KeyOf != nil {
		return s.KeyOf(user)
	}

	return notificationUserKey(user)
}

func (s SQLNotifications) owned(user any) *db.Query {
	return db.Table(s.table()).WhereEq("notifiable_type", s.morph()).WhereEq("notifiable_id", s.key(user))
}

// List implements Store.
func (s SQLNotifications) List(ctx context.Context, user any, limit int) ([]Stored, error) {
	rows, err := s.owned(user).Select("id", "data", "read_at", "created_at").
		OrderByDesc("created_at").Limit(limit).Get[notificationRow](ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Stored, len(rows))
	for i, row := range rows {
		data := map[string]any{}
		_ = json.Unmarshal([]byte(row.Data), &data)
		out[i] = Stored{ID: row.ID, Data: data, ReadAt: row.ReadAt, CreatedAt: row.CreatedAt}
	}

	return out, nil
}

// UnreadCount implements Store.
func (s SQLNotifications) UnreadCount(ctx context.Context, user any) (int, error) {
	return s.owned(user).WhereNull("read_at").Count(ctx)
}

// MarkRead implements Store.
func (s SQLNotifications) MarkRead(ctx context.Context, user any, id string) (bool, error) {
	found, err := s.owned(user).WhereEq("id", id).Count(ctx)
	if err != nil || found == 0 {
		return false, err
	}
	_, err = s.owned(user).WhereEq("id", id).WhereNull("read_at").Update(ctx, db.Values{"read_at": time.Now().UTC()})

	return err == nil, err
}

// Delete implements Store.
func (s SQLNotifications) Delete(ctx context.Context, user any, id string) (bool, error) {
	deleted, err := s.owned(user).WhereEq("id", id).Delete(ctx)

	return deleted > 0, err
}

// DeleteAll implements Store.
func (s SQLNotifications) DeleteAll(ctx context.Context, user any) error {
	_, err := s.owned(user).Delete(ctx)

	return err
}

// Send implements Store.
func (s SQLNotifications) Send(ctx context.Context, users []any, data Data) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	rows := make([]db.Values, len(users))
	for i, user := range users {
		rows[i] = db.Values{
			"id": newNotificationID(), "type": notificationType, "notifiable_type": s.morph(), "notifiable_id": s.key(user),
			"data": string(payload), "read_at": nil, "created_at": now, "updated_at": now,
		}
	}
	if len(rows) == 0 {
		return nil
	}

	return db.Table(s.table()).Insert(ctx, rows...)
}

func notificationUserKey(user any) any {
	raw, err := json.Marshal(user)
	if err != nil {
		return ""
	}
	var props map[string]any
	if json.Unmarshal(raw, &props) != nil {
		return ""
	}
	if id := props["id"]; id != nil {
		return fmt.Sprint(id)
	}
	return ""
}

func newNotificationID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
