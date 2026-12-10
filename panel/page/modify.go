package page

import (
	"fmt"
)

// EditView adds an edit that runs on every request after View and the page's
// earlier edits. The edit finds nodes by key (View.Section, View.Field,
// View.Action…) and inserts, replaces or removes around them; an error it
// returns fails the request like an error from View. A node an edit names and
// the page lacks fails the request too, naming the keys the page has: mark a
// node that is only sometimes there with Optional.
func (page *Page) EditView(edit ViewEdit) {
	if edit == nil {
		panic(fmt.Sprintf("panel: page %q: EditView got a nil edit", page.Path))
	}
	page.Edits = append(page.Edits, edit)
}

// applyEdits runs the page's edits on one request's tree and header actions.
func (page *Page) ApplyEdits(s *PageBuilder, ctx *PageCtx, tree any, header []any) (any, []any, error) {
	v := &View{Ctx: ctx.Ctx, Root: tree, HeaderNodes: header}
	fields := FormFieldNames(ctx.Ctx, tree)
	for _, edit := range page.Edits {
		if err := edit(s, ctx, v); err != nil {
			return nil, nil, err
		}
		if v.Err != nil {
			return nil, nil, fmt.Errorf("panel: page %q: %w", page.ResolvedRouteName(), v.Err)
		}
	}

	if err := MarkAddedFields(ctx.Ctx, fields, v.Root); err != nil {
		return nil, nil, fmt.Errorf("panel: page %q: %w", page.ResolvedRouteName(), err)
	}

	return v.Root, v.HeaderNodes, nil
}
