package panel

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	notificationpkg "go.feluqa.numerimondes.com/notifications"
	"go.laravel.com/web"
)

const (
	defaultNotificationLimit = 20
	maxNotificationLimit     = 50
)

var digits = regexp.MustCompile(`^\d+$`)

// notificationsRoute is the bell's API under {prefix}/api/notifications: list with
// the unread count, mark one read, delete one, delete all; scoped to the signed-in user.
func (p *Panel) notificationsRoute(r *web.Request, path string) *web.Response {
	parts := strings.Split(path, "/")
	if len(parts) < 2 || parts[0] != "api" || parts[1] != "notifications" || len(parts) > 4 {
		return nil
	}
	if p.Notifications == nil || p.Notifications.Store == nil {
		return nil
	}
	user := p.user(r)
	if user == nil {
		if p.loginPath() != "" || !p.AllowGuests {
			return jsonStatus(http.StatusUnauthorized, "Unauthenticated.")
		}

		return jsonStatus(http.StatusNotFound, "No authenticated notifiable user.")
	}
	id, verb := part(parts, 2), part(parts, 3)
	store, ctx := p.Notifications.Store, r.Context()
	switch {
	case r.Method == http.MethodGet && id == "":
		return p.notificationIndex(r, user)
	case r.Method == http.MethodDelete && id == "":
		return noContent(store.DeleteAll(ctx, user))
	case r.Method == http.MethodDelete && verb == "":
		return owned(store.Delete(ctx, user, id))
	case r.Method == http.MethodPost && verb == "read":
		return owned(store.MarkRead(ctx, user, id))
	}

	return nil
}

func part(parts []string, i int) string {
	if i < len(parts) {
		return parts[i]
	}

	return ""
}

func (p *Panel) notificationIndex(r *web.Request, user any) *web.Response {
	limit := defaultNotificationLimit
	if raw := r.URL.Query().Get("limit"); digits.MatchString(raw) {
		n, _ := strconv.Atoi(raw)
		limit = max(1, min(maxNotificationLimit, n))
	}
	store := p.Notifications.Store
	rows, err := store.List(r.Context(), user, limit)
	if err != nil {
		return web.Fail(err)
	}
	unread, err := store.UnreadCount(r.Context(), user)
	if err != nil {
		return web.Fail(err)
	}
	data := make([]any, len(rows))
	for i, row := range rows {
		data[i] = projectNotification(row)
	}

	return web.JSON(map[string]any{"data": data, "unreadCount": unread})
}

func noContent(err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func owned(found bool, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return jsonStatus(http.StatusNotFound, "Notification not found.")
	}

	return web.NoContent()
}

// projectNotification never trusts a key's presence or type in stored data.
func projectNotification(row notificationpkg.Stored) map[string]any {
	data := row.Data
	optional := func(v any) any {
		if v == nil {
			return nil
		}

		return notificationText(v)
	}

	return map[string]any{
		"id":        row.ID,
		"title":     notificationText(data["title"]),
		"body":      optional(data["body"]),
		"icon":      optional(data["icon"]),
		"color":     optional(data["color"]),
		"actions":   notificationLinks(data["actions"]),
		"readAt":    isoTime(row.ReadAt),
		"createdAt": isoTime(&row.CreatedAt),
	}
}

func notificationText(v any) string {
	if s, ok := scalarString(v); ok {
		return s
	}

	return ""
}

func isoTime(t *time.Time) any {
	if t == nil || t.IsZero() {
		return nil
	}

	return t.UTC().Format("2006-01-02T15:04:05+00:00")
}

func notificationLinks(v any) []any {
	list, _ := v.([]any)
	out := []any{}
	for _, item := range list {
		action, ok := item.(map[string]any)
		if !ok {
			continue
		}
		link := map[string]any{"label": notificationText(action["label"]), "url": notificationText(action["url"])}
		if action["newTab"] == true {
			link["newTab"] = true
		}
		out = append(out, link)
	}

	return out
}

func jsonRoundTrip(in, out any) error {
	raw, err := json.Marshal(in)
	if err != nil {
		return err
	}

	return json.Unmarshal(raw, out)
}

// userKey is a user's "id" as text, read like the user prop is.
func userKey(user any) string {
	props, _ := userProp(user).(map[string]any)

	return phpString(props["id"])
}
