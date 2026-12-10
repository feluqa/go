package delivery

import tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
import (
	actionspkg "go.feluqa.numerimondes.com/actions"
	querydata "go.feluqa.numerimondes.com/data"
	formspkg "go.feluqa.numerimondes.com/forms"
	"go.feluqa.numerimondes.com/panel/internal/httpkit"

	"go.feluqa.numerimondes.com/panel/request"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"go.feluqa.numerimondes.com/tables"
	"go.laravel.com/date"
	"go.laravel.com/web"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const exportChunk = 500

func exportEndpoints() []httpkit.Endpoint[*endpointCtx] {
	return []httpkit.Endpoint[*endpointCtx]{{Method: http.MethodGet, Pattern: []string{"tables", ":table", "export", ":action"}, Run: tableExport}}
}

// tableExport is GET tables/{table}/export/{action}: the table's rows as CSV or XLSX,
// only for a reachable, authorized ExportAction of this very table.
func tableExport(c *endpointCtx) (any, error) {
	ctx := c.ctx()
	table, okTable := c.res.s.ReachableTable(ctx, c.arg(0))
	action, okAction := c.res.s.ReachableAction(ctx, c.arg(1))
	if !okTable || !okAction || action.SpecMap()["type"] != "custom" || action.SpecMap()["handler"] != actionspkg.ExportHandler || !table.HasHeaderOrBulkAction(ctx, action.Name()) {
		return nil, request.NotFound("Export not found on this table.")
	}
	params := bag(action.SpecMap()["params"])
	formats, _ := params["formats"].([]string)
	maxRows := toInt(params["maxRows"])
	query := c.queryParams(c.r.URL.Query())
	format, _ := query["format"].(string)
	if _, sent := query["format"]; !sent && len(formats) > 0 {
		format = formats[0]
	}
	if !slices.Contains(formats, format) {
		return nil, request.Unprocessable(ctx.Trans("export.unknown_format", "format", format))
	}
	st := c.step(table, query)
	base, err := st.base()
	if err != nil {
		return nil, err
	}
	scoped, err := st.applyTableState(base)
	if err != nil {
		return nil, err
	}
	if raw, sent := query["ids"]; sent {
		ids, err := selectionIDs(raw)
		if err != nil {
			return nil, err
		}
		if scoped, err = st.driver.Where(scoped, querydata.Clause{Target: querydata.Target{Field: st.driver.KeyName()}, Op: "in", Value: ids}); err != nil {
			return nil, err
		}
	}
	count, err := st.driver.Count(ctx, scoped)
	if err != nil {
		return nil, err
	}
	if count > maxRows {
		return nil, request.Unprocessable(ctx.Trans("export.too_many_rows", "count", thousands(count), "max", thousands(maxRows)))
	}
	columns, err := exportColumns(ctx, table, query["columns"])
	if err != nil {
		return nil, err
	}
	ordered, err := st.driver.OrderBy(scoped, querydata.Target{Field: st.driver.KeyName()}, "asc")
	if err != nil {
		return nil, err
	}
	name, _ := params["filename"].(string)
	if name == "" {
		name = table.Name() + "-" + date.Now(c.r.Context()).In(ctx.Location()).Format("2006-01-02")
	}
	name += "." + format
	rows := func(yield func([][]any) error) error {
		window := querydata.Window{Select: st.projectionTargets(), Records: st.table.TypedRows()}
		for page := 1; ; page++ {
			window.Offset, window.Limit = (page-1)*exportChunk, exportChunk
			chunk, err := st.driver.Rows(ctx, ordered, window)
			if err != nil {
				return err
			}
			if len(chunk) > 0 {
				if err := yield(exportCells(ctx, table, columns, chunk, st.driver.KeyName())); err != nil {
					return err
				}
			}
			if len(chunk) < exportChunk {
				return nil
			}
		}
	}
	headers := exportHeaders(columns)
	contentType := "text/csv; charset=UTF-8"
	write := func(w io.Writer) error { return tables.WriteCSV(w, headers, rows, supportformat.ToString) }
	if format == actionspkg.ExportXLSX {
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		write = func(w io.Writer) error { return tables.WriteXLSX(w, headers, rows, supportformat.ToString) }
	}

	return web.StreamDownload(name, write).
		WithHeader("Content-Type", contentType).
		WithHeader("Content-Disposition", disposition(name)).
		WithHeader("Cache-Control", "no-store").
		WithHeader("X-Content-Type-Options", "nosniff"), nil
}

func selectionIDs(raw any) ([]any, error) {
	list, ok := raw.([]any)
	if !ok || len(list) == 0 {
		return nil, request.Invalid(formspkg.ValidationErrors{"ids": {"The ids field must be an array."}})
	}
	for i, id := range list {
		if s, ok := id.(string); !ok || s == "" {
			key := "ids." + strconv.Itoa(i)

			return nil, request.Invalid(formspkg.ValidationErrors{key: {"The " + key + " field must be an integer or a string."}})
		}
	}

	return list, nil
}

func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}

	return s
}

var unsafeFilename = regexp.MustCompile(`[^\x20-\x7E]|[/\\%"]`)

func disposition(filename string) string {
	fallback := unsafeFilename.ReplaceAllString(filename, "_")
	safe := strings.NewReplacer("/", "_", `\`, "_").Replace(filename)
	if fallback == safe {
		return `attachment; filename="` + fallback + `"`
	}

	return `attachment; filename="` + fallback + `"; filename*=UTF-8''` + url.PathEscape(safe)
}

// exportColumns: the request's columns[] in declared order, else the enabled ones.
func exportColumns(ctx *request.Ctx, table *tableview.TableBuilder, requested any) ([]*tableview.Column, error) {
	all := table.VisibleLeafColumns(ctx)
	list, isList := requested.([]any)
	if !isList {
		enabled := []*tableview.Column{}
		for _, col := range all {
			if spec := col.ExportSpec(); spec == nil || !spec.Disabled {
				enabled = append(enabled, col)
			}
		}
		if len(enabled) > 0 {
			return enabled, nil
		}

		return all, nil
	}
	picked := []*tableview.Column{}
	for _, col := range all {
		if slices.Contains(list, any(col.Name())) {
			picked = append(picked, col)
		}
	}
	if len(picked) == 0 {
		return nil, request.Unprocessable("None of the requested columns can be exported.")
	}

	return picked, nil
}

func exportHeaders(columns []*tableview.Column) []any {
	out := make([]any, len(columns))
	for i, col := range columns {
		label := col.Name()
		if col.LabelText() != "" {
			label = col.LabelText()
		}
		if spec := col.ExportSpec(); spec != nil && spec.Label != "" {
			label = spec.Label
		}
		out[i] = label
	}

	return out
}

// exportCells is one list per row: Export.As when set, else the projected screen value.
func exportCells(ctx *request.Ctx, table *tableview.TableBuilder, columns []*tableview.Column, rows []tables.Row, keyName string) [][]any {
	projected := tableview.ProjectTableRows(ctx, table, rows, keyName)
	out := make([][]any, len(rows))
	for i, row := range rows {
		cells := make([]any, len(columns))
		for j, col := range columns {
			var value any
			if spec := col.ExportSpec(); spec != nil && spec.As != nil {
				value = spec.As(querydata.Get(row, col.Name()), row)
			} else {
				value = projected[i][col.Name()]
			}
			cells[j] = exportCell(ctx, col, value)
		}
		out[i] = cells
	}

	return out
}

// exportCell is the text the table shows: booleans and badge or select labels
// resolve here, since a file has no renderer; numbers stay numbers.
func exportCell(ctx *request.Ctx, col *tableview.Column, value any) any {
	labels := map[string]any{}
	if raw, ok := bag(col.KindMeta()["badge"])["labels"].(map[string]any); ok {
		labels = raw
	}
	choices := make([]tables.ExportChoice, 0, len(col.EditOptions()))
	for _, raw := range col.EditOptions() {
		option := bag(raw)
		choices = append(choices, tables.ExportChoice{Value: option["value"], Label: option["label"]})
	}
	return tables.ExportValue(value, tables.ExportValueOptions{Kind: col.KindName(), BadgeLabels: labels, Choices: choices, Location: ctx.Location(), Yes: ctx.Trans("export.yes"), No: ctx.Trans("export.no")})
}
