package panel

import (
	"context"
	"crypto/rand"
	"fmt"
	"go.feluqa.numerimondes.com/support"
	"slices"
	"sync"
	"time"
)

// NotificationLink is a link on a notification; links only, never a server closure.
type NotificationLink struct {
	Label  string `json:"label"`
	URL    string `json:"url"`
	NewTab bool   `json:"newTab,omitempty"`
}

// NotificationData is a notification's stored payload; only Title is always present.
type NotificationData struct {
	Title   string             `json:"title"`
	Body    string             `json:"body,omitempty"`
	Icon    string             `json:"icon,omitempty"`
	Color   string             `json:"color,omitempty"`
	Actions []NotificationLink `json:"actions,omitempty"`
}

// Notification builds a database notification for the header bell:
//
//	panel.NewNotification("Booking confirmed").Success().
//		Link("View", "/panel/bookings/42").SendTo(ctx, store, user)
type Notification struct{ data NotificationData }

// NewNotification starts a notification with its title.
func NewNotification(title string) *Notification {
	return &Notification{data: NotificationData{Title: title}}
}

// Body is the text under the title.
func (n *Notification) Body(body string) *Notification { n.data.Body = body; return n }

// Icon is a Lucide icon name; it overrides the status default.
func (n *Notification) Icon(icon string) *Notification { n.data.Icon = icon; return n }

// Color is success / warning / danger / info, or a registered custom color.
func (n *Notification) Color(color support.Color) *Notification {
	n.data.Color = string(color)
	return n
}

// Success tints the notification green.
func (n *Notification) Success() *Notification { return n.Color("success") }

// Warning tints the notification amber.
func (n *Notification) Warning() *Notification { return n.Color("warning") }

// Danger tints the notification red.
func (n *Notification) Danger() *Notification { return n.Color("danger") }

// Info tints the notification blue.
func (n *Notification) Info() *Notification { return n.Color("info") }

// Link adds a link button; newTab opens it in a new tab.
func (n *Notification) Link(label, url string, newTab ...bool) *Notification {
	n.data.Actions = append(n.data.Actions, NotificationLink{Label: label, URL: url, NewTab: flag(newTab)})

	return n
}

// Data is the payload the store keeps.
func (n *Notification) Data() NotificationData { return n.data }

// SendTo stores one notification per user, now.
func (n *Notification) SendTo(ctx context.Context, store NotificationStore, users ...any) error {
	return store.Send(ctx, users, n.data)
}

// StoredNotification is one stored notification, decoded.
type StoredNotification struct {
	ID        string
	Data      map[string]any
	ReadAt    *time.Time
	CreatedAt time.Time
}

// NotificationStore is where the bell's notifications live; every call is scoped to one user.
type NotificationStore interface {
	// List is the user's notifications, newest first.
	List(ctx context.Context, user any, limit int) ([]StoredNotification, error)
	UnreadCount(ctx context.Context, user any) (int, error)
	// MarkRead and Delete answer false when the user owns no such notification.
	MarkRead(ctx context.Context, user any, id string) (bool, error)
	Delete(ctx context.Context, user any, id string) (bool, error)
	DeleteAll(ctx context.Context, user any) error
	Send(ctx context.Context, users []any, data NotificationData) error
}

// Notifications turns on the header bell.
type Notifications struct {
	Store NotificationStore
	// PollInterval is the bell's refresh in seconds; 0 means 30, negative means no polling.
	PollInterval int
}

func (n *Notifications) pollProp() any {
	switch {
	case n == nil || n.Store == nil:
		return nil
	case n.PollInterval < 0:
		return nil
	case n.PollInterval == 0:
		return 30 * 1000
	}

	// The client polls in milliseconds; PollInterval is in seconds, like PHP and Node.
	return n.PollInterval * 1000
}

// MemoryNotifications is an in-process store for tests and demos; KeyOf names a
// user (default: its "id" through panelProps or JSON).
type MemoryNotifications struct {
	KeyOf func(user any) string
	mu    sync.Mutex
	rows  []memoryNotification
}

type memoryNotification struct {
	StoredNotification
	owner string
}

func (m *MemoryNotifications) key(user any) string {
	if m.KeyOf != nil {
		return m.KeyOf(user)
	}

	return userKey(user)
}

func (m *MemoryNotifications) own(user any) []int {
	key, out := m.key(user), []int{}
	for i, row := range m.rows {
		if row.owner == key {
			out = append(out, i)
		}
	}

	return out
}

// List implements NotificationStore.
func (m *MemoryNotifications) List(_ context.Context, user any, limit int) ([]StoredNotification, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []StoredNotification{}
	own := m.own(user)
	for i := len(own) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, m.rows[own[i]].StoredNotification)
	}

	return out, nil
}

// UnreadCount implements NotificationStore.
func (m *MemoryNotifications) UnreadCount(_ context.Context, user any) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, i := range m.own(user) {
		if m.rows[i].ReadAt == nil {
			count++
		}
	}

	return count, nil
}

func (m *MemoryNotifications) find(user any, id string) int {
	for _, i := range m.own(user) {
		if m.rows[i].ID == id {
			return i
		}
	}

	return -1
}

// MarkRead implements NotificationStore.
func (m *MemoryNotifications) MarkRead(_ context.Context, user any, id string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.find(user, id)
	if i >= 0 && m.rows[i].ReadAt == nil {
		now := time.Now().UTC()
		m.rows[i].ReadAt = &now
	}

	return i >= 0, nil
}

// Delete implements NotificationStore.
func (m *MemoryNotifications) Delete(_ context.Context, user any, id string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.find(user, id)
	if i >= 0 {
		m.rows = slices.Delete(m.rows, i, i+1)
	}

	return i >= 0, nil
}

// DeleteAll implements NotificationStore.
func (m *MemoryNotifications) DeleteAll(_ context.Context, user any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := m.key(user)
	m.rows = slices.DeleteFunc(m.rows, func(row memoryNotification) bool { return row.owner == key })

	return nil
}

// Send implements NotificationStore.
func (m *MemoryNotifications) Send(_ context.Context, users []any, data NotificationData) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, user := range users {
		m.rows = append(m.rows, memoryNotification{
			StoredNotification: StoredNotification{ID: newUUID(), Data: dataMap(data), CreatedAt: time.Now().UTC()},
			owner:              m.key(user),
		})
	}

	return nil
}

func dataMap(data NotificationData) map[string]any {
	out := map[string]any{}
	_ = jsonRoundTrip(data, &out)

	return out
}

// newUUID is a random (v4) UUID, the id Laravel gives a database notification.
func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
