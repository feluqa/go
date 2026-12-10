package httpkit

import (
	"net/url"
	"regexp"
	"sort"
	"strings"

	formspkg "go.feluqa.numerimondes.com/forms"
	"go.laravel.com/inertia"
	"go.laravel.com/session"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

var pathParam = regexp.MustCompile(`^\{([A-Za-z_][A-Za-z0-9_]*)\}$`)

// MatchPath matches "posts/{post}/edit" against "posts/7/edit".
func MatchPath(pattern, path string) (map[string]string, bool) {
	want := SplitPath(pattern)
	got := SplitPath(path)
	if len(want) != len(got) {
		return nil, false
	}
	params := map[string]string{}
	for i, segment := range want {
		if m := pathParam.FindStringSubmatch(segment); m != nil {
			value, err := url.PathUnescape(got[i])
			if err != nil {
				return nil, false
			}
			params[m[1]] = value
		} else if segment != got[i] {
			return nil, false
		}
	}

	return params, true
}

// SplitPath returns the nonempty segments of a route.
func SplitPath(path string) []string {
	out := []string{}
	for _, part := range strings.Split(path, "/") {
		if part != "" {
			out = append(out, part)
		}
	}

	return out
}

// JSONStatus returns an HTTP status with a JSON message.
func JSONStatus(status int, message string) *web.Response {
	return web.JSON(map[string]any{"message": message}).WithStatus(status)
}

// RedirectVisit redirects within the app or requests an Inertia location visit.
func RedirectVisit(location string) *web.Response {
	if strings.HasPrefix(location, "/") && !strings.HasPrefix(location, "//") {
		return web.Redirect(location)
	}

	return inertia.Location(location)
}

// BackTo redirects to the Referer when it is the same page, else to fallback.
func BackTo(r *web.Request, fallback string) *web.Response {
	if referer := r.Header.Get("Referer"); referer != "" {
		if u, err := r.URL.Parse(referer); err == nil && u.Host == r.Host && u.Path == fallback {
			return web.Redirect(u.RequestURI())
		}
	}

	return web.Redirect(fallback)
}

// FlashErrors puts validation errors in the session's default bag; Inertia's
// middleware hands the first message per key to the page (under the visit's error bag).
func FlashErrors(r *web.Request, errs formspkg.ValidationErrors) {
	if !r.HasSession() {
		return
	}
	keys := make([]string, 0, len(errs))
	for key := range errs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	fields := validation.Errors{}
	for _, key := range keys {
		for _, message := range errs[key] {
			fields.Add(key, message)
		}
	}
	r.Session().FlashErrors(session.DefaultBag, fields)
}

// Part returns the route segment at i if present.
func Part(parts []string, i int) string {
	if i >= 0 && i < len(parts) {
		return parts[i]
	}

	return ""
}

// PathParameterMatch returns the route parameter match and its captured name.
func PathParameterMatch(segment string) []string { return pathParam.FindStringSubmatch(segment) }

// IsPathParameter reports whether the route segment names a parameter.
func IsPathParameter(segment string) bool { return pathParam.MatchString(segment) }

// IsDigits reports whether the string is a nonempty ASCII decimal sequence.
func IsDigits(value string) bool { return digits.MatchString(value) }

var digits = regexp.MustCompile(`^\d+$`)
