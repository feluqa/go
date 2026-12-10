package panel

import (
	supportformat "go.feluqa.numerimondes.com/support/format"
	"net/http"
	"regexp"
	"strconv"
	"strings"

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
		data[i] = notificationpkg.Project(row)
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

// userKey is a user's "id" as text, read like the user prop is.
func userKey(user any) string {
	props, _ := userProp(user).(map[string]any)

	return supportformat.ToString(props["id"])
}
