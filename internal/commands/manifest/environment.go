package manifest

import "strings"

func toolEnvironment(base []string) []string {
	values := map[string]string{"GOWORK": "off"}
	for _, entry := range base {
		key, value, ok := strings.Cut(entry, "=")
		if ok && key == "GOFLAGS" {
			values["GOFLAGS"] = value
		}
	}
	if values["GOFLAGS"] == "" {
		values["GOFLAGS"] = "-mod=mod"
	}
	out := make([]string, 0, len(base)+len(values))
	for _, entry := range base {
		key, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if _, replace := values[key]; !replace {
			out = append(out, entry)
		}
	}
	for key, value := range values {
		out = append(out, key+"="+value)
	}
	return out
}
