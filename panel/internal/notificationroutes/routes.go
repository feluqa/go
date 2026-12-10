package notificationroutes

import (
	"net/http"
	"strconv"
	"strings"

	notificationpkg "go.feluqa.numerimondes.com/notifications"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"
	"go.laravel.com/web"
)

const (
	defaultNotificationLimit = 20
	maxNotificationLimit     = 50
)

// Serve is the bell's API under {prefix}/api/notifications: list with
// the unread count, mark one read, delete one, delete all; scoped to the signed-in user.
func Serve(r *web.Request, path string, config *notificationpkg.Config, userFor func(*web.Request) any, requireUser bool) *web.Response {
	parts := strings.Split(path, "/")
	if len(parts) < 2 || parts[0] != "api" || parts[1] != "notifications" || len(parts) > 4 {
		return nil
	}
	if config == nil || config.Store == nil {
		return nil
	}
	user := userFor(r)
	if user == nil {
		if requireUser {
			return httpkit.JSONStatus(http.StatusUnauthorized, "Unauthenticated.")
		}

		return httpkit.JSONStatus(http.StatusNotFound, "No authenticated notifiable user.")
	}
	id, verb := httpkit.Part(parts, 2), httpkit.Part(parts, 3)
	store, ctx := config.Store, r.Context()
	switch {
	case r.Method == http.MethodGet && id == "":
		return notificationIndex(r, store, user)
	case r.Method == http.MethodDelete && id == "":
		return noContent(store.DeleteAll(ctx, user))
	case r.Method == http.MethodDelete && verb == "":
		return owned(store.Delete(ctx, user, id))
	case r.Method == http.MethodPost && verb == "read":
		return owned(store.MarkRead(ctx, user, id))
	}

	return nil
}

func notificationIndex(r *web.Request, store notificationpkg.Store, user any) *web.Response {
	limit := defaultNotificationLimit
	if raw := r.URL.Query().Get("limit"); httpkit.IsDigits(raw) {
		n, _ := strconv.Atoi(raw)
		limit = max(1, min(maxNotificationLimit, n))
	}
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
		return httpkit.JSONStatus(http.StatusNotFound, "Notification not found.")
	}

	return web.NoContent()
}
