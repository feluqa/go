package delivery

import (
	"go.feluqa.numerimondes.com/panel/internal/httpkit"
	pagebuilder "go.feluqa.numerimondes.com/panel/page"
	"go.feluqa.numerimondes.com/panel/request"
)

func FindPage(pages []*pagebuilder.Page, path string) (*pagebuilder.Page, map[string]string) {
	for _, page := range pages {
		if params, ok := httpkit.MatchPath(page.Path, path); ok {
			return page, params
		}
	}

	return nil, nil
}

func labelText(ctx *request.Ctx, label string, fn func(*request.Ctx) string) string {
	if fn != nil {
		return fn(ctx)
	}

	return ctx.Text(label)
}
