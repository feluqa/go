package notifications

import (
	"context"
	"testing"
)

func TestMemoryNotificationsAreScopedToEachUser(t *testing.T) {
	ctx := context.Background()
	store := &MemoryNotifications{KeyOf: func(user any) string { return user.(string) }}
	if err := store.Send(ctx, []any{"alice", "bob"}, Data{Title: "Saved"}); err != nil {
		t.Fatal(err)
	}
	alice, err := store.List(ctx, "alice", 20)
	if err != nil || len(alice) != 1 || alice[0].Data["title"] != "Saved" {
		t.Fatalf("alice notifications = %#v, %v", alice, err)
	}
	if count, err := store.UnreadCount(ctx, "bob"); err != nil || count != 1 {
		t.Fatalf("bob unread count = %d, %v", count, err)
	}
	if _, err := store.MarkRead(ctx, "alice", alice[0].ID); err != nil {
		t.Fatal(err)
	}
	if count, _ := store.UnreadCount(ctx, "alice"); count != 0 {
		t.Fatalf("alice unread count = %d, want 0", count)
	}
	if found, err := store.Delete(ctx, "bob", alice[0].ID); err != nil || found {
		t.Fatalf("cross-user delete = %v, %v; want false", found, err)
	}
}
