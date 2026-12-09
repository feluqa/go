package names

import "sort"

// Duplicate returns the first repeated key in sorted order.
func Duplicate(keys []string) (string, bool) {
	keys = append([]string(nil), keys...)
	sort.Strings(keys)
	for index := 1; index < len(keys); index++ {
		if keys[index] == keys[index-1] {
			return keys[index], true
		}
	}
	return "", false
}
