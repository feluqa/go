package permission

import (
	"fmt"
	"strings"
)

// Matcher is the replacement boundary for wildcard syntax and implication rules.
type Matcher interface {
	Validate(string) error
	Implies(assigned, requested string) (bool, error)
}
type WildcardPermission struct{}

func (WildcardPermission) Validate(name string) error {
	for _, part := range strings.Split(name, ".") {
		for _, sub := range strings.Split(part, ",") {
			if strings.TrimSpace(sub) == "" {
				return fmt.Errorf("%w: %q", ErrWildcard, name)
			}
		}
	}
	return nil
}
func (w WildcardPermission) Implies(assigned, requested string) (bool, error) {
	if err := w.Validate(assigned); err != nil {
		return false, err
	}
	if err := w.Validate(requested); err != nil {
		return false, err
	}
	target := strings.Split(requested, ".")
	for i, part := range strings.Split(assigned, ".") {
		if i >= len(target) {
			return false, nil
		}
		match := false
		for _, sub := range strings.Split(part, ",") {
			if sub == "*" || sub == target[i] {
				match = true
				break
			}
		}
		if !match {
			return false, nil
		}
	}
	return true, nil
}
