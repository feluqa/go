package node

import "go.feluqa.numerimondes.com/support"

// ReplaceList applies a replacement to each child in order.
func ReplaceList(list []any, fn func(any) any) {
	for i, child := range list {
		list[i] = fn(child)
	}
}

// IncludedList returns the children accepted by the caller's visibility policy.
func IncludedList[C any](ctx C, list any, include func(C, any) bool) []any {
	out := []any{}
	for _, child := range support.AsList(list) {
		if include(ctx, child) {
			out = append(out, child)
		}
	}
	return out
}
