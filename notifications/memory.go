package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"
)

// MemoryNotifications is an in-process store for tests and demos; KeyOf names a
// user (default: its "id" through panelProps or JSON).
type MemoryNotifications struct {
	KeyOf func(user any) string
	mu    sync.Mutex
	rows  []memoryNotification
}

type memoryNotification struct {
	Stored
	owner string
}

func (m *MemoryNotifications) key(user any) string {
	if m.KeyOf != nil {
		return m.KeyOf(user)
	}

	return fmt.Sprint(notificationUserKey(user))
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

// List implements Store.
func (m *MemoryNotifications) List(_ context.Context, user any, limit int) ([]Stored, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Stored{}
	own := m.own(user)
	for i := len(own) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, m.rows[own[i]].Stored)
	}

	return out, nil
}

// UnreadCount implements Store.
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

// MarkRead implements Store.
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

// Delete implements Store.
func (m *MemoryNotifications) Delete(_ context.Context, user any, id string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.find(user, id)
	if i >= 0 {
		m.rows = slices.Delete(m.rows, i, i+1)
	}

	return i >= 0, nil
}

// DeleteAll implements Store.
func (m *MemoryNotifications) DeleteAll(_ context.Context, user any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := m.key(user)
	m.rows = slices.DeleteFunc(m.rows, func(row memoryNotification) bool { return row.owner == key })

	return nil
}

// Send implements Store.
func (m *MemoryNotifications) Send(_ context.Context, users []any, data Data) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, user := range users {
		m.rows = append(m.rows, memoryNotification{
			Stored: Stored{ID: newNotificationID(), Data: dataMap(data), CreatedAt: time.Now().UTC()},
			owner:  m.key(user),
		})
	}

	return nil
}

func dataMap(data Data) map[string]any {
	out := map[string]any{}
	raw, _ := json.Marshal(data)
	_ = json.Unmarshal(raw, &out)

	return out
}
