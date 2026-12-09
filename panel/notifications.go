package panel

import (
	"context"
	"crypto/rand"
	"fmt"
	notificationpkg "go.feluqa.numerimondes.com/notifications"
	"slices"
	"sync"
	"time"
)

// Notifications turns on the header bell.
type Notifications struct {
	Store notificationpkg.Store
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
	notificationpkg.Stored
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
func (m *MemoryNotifications) List(_ context.Context, user any, limit int) ([]notificationpkg.Stored, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []notificationpkg.Stored{}
	own := m.own(user)
	for i := len(own) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, m.rows[own[i]].Stored)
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
func (m *MemoryNotifications) Send(_ context.Context, users []any, data notificationpkg.Data) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, user := range users {
		m.rows = append(m.rows, memoryNotification{
			Stored: notificationpkg.Stored{ID: newUUID(), Data: dataMap(data), CreatedAt: time.Now().UTC()},
			owner:  m.key(user),
		})
	}

	return nil
}

func dataMap(data notificationpkg.Data) map[string]any {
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
