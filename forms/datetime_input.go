package forms

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var datetimeInstant = regexp.MustCompile(`(?i)^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(:\d{2}(\.\d+)?)?\s*(Z|[+-]\d{2}:?\d{2})$`)

// NormalizeDatetimeInput converts submitted datetime instants to wall-clock
// strings in location. Only the supplied field paths are changed; paths may
// use "*" for repeated rows. Non-instant values pass through unchanged.
func NormalizeDatetimeInput(input map[string]any, fieldPaths []string, location *time.Location) map[string]any {
	if location == nil {
		location = time.UTC
	}
	for _, path := range fieldPaths {
		if path == "" {
			continue
		}
		mapAt(input, strings.Split(path, "."), func(value any) any {
			return datetimeInLocation(value, location)
		})
	}

	return input
}

func mapAt(data any, segments []string, fn func(any) any) {
	if len(segments) == 0 {
		return
	}
	head, rest := segments[0], segments[1:]
	visit := func(get func() any, set func(any)) {
		if len(rest) == 0 {
			set(fn(get()))
		} else {
			mapAt(get(), rest, fn)
		}
	}
	switch value := data.(type) {
	case map[string]any:
		for key := range value {
			if head == "*" || key == head {
				visit(func() any { return value[key] }, func(next any) { value[key] = next })
			}
		}
	case []any:
		for index := range value {
			if head == "*" || head == strconv.Itoa(index) {
				visit(func() any { return value[index] }, func(next any) { value[index] = next })
			}
		}
	}
}

func datetimeInLocation(value any, location *time.Location) any {
	text, ok := value.(string)
	if !ok || !datetimeInstant.MatchString(text) {
		return value
	}
	normalized := strings.Replace(text, " ", "T", 1)
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04Z07:00", "2006-01-02T15:04:05Z0700", "2006-01-02T15:04Z0700"} {
		if instant, err := time.Parse(layout, normalized); err == nil {
			return instant.In(location).Format("2006-01-02 15:04:05")
		}
	}
	return value
}
