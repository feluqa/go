package page

import (
	"errors"

	actionspkg "feluqa.com/actions"
	actionview "feluqa.com/panel/dsl/actions"

	"feluqa.com/panel/request"
)

func keyOf(fn func(*request.Ctx, []any) error) RecordFunc {
	return func(ctx *actionview.ActionCtx) (*actionspkg.Effects, error) {
		key := ctx.Key()
		if key == nil {
			return nil, errors.New("panel: no row key")
		}

		return nil, fn(ctx.Ctx, []any{key})
	}
}

func selectionOf(fn func(*request.Ctx, []any) error) RecordFunc {
	return func(ctx *actionview.ActionCtx) (*actionspkg.Effects, error) { return nil, fn(ctx.Ctx, ctx.Selection) }
}
