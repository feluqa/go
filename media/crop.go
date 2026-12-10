package media

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var cropAspectPattern = regexp.MustCompile(`^(?:free|\d+(?:\.\d+)?:\d+(?:\.\d+)?)$`)

// NormalizeCropAspects validates, trims, and deduplicates crop aspect values.
func NormalizeCropAspects(aspects []string) ([]string, error) {
	if len(aspects) == 0 {
		return nil, fmt.Errorf("at least one crop aspect is required")
	}
	out := []string{}
	seen := map[string]bool{}
	for _, aspect := range aspects {
		value := strings.TrimSpace(aspect)
		if !cropAspectPattern.MatchString(value) || zeroCropSide(value) {
			return nil, fmt.Errorf("invalid crop aspect %q: use W:H (for example 16:9) or free", aspect)
		}
		if !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out, nil
}

func zeroCropSide(value string) bool {
	if value == "free" {
		return false
	}
	w, h, _ := strings.Cut(value, ":")
	wf, _ := strconv.ParseFloat(w, 64)
	hf, _ := strconv.ParseFloat(h, 64)
	return wf <= 0 || hf <= 0
}
