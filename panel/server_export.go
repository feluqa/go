package panel

import (
	"archive/zip"
	"bufio"
	"fmt"
	querydata "go.feluqa.numerimondes.com/data"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/web"
)

const exportChunk = 500

func exportEndpoints() []endpoint {
	return []endpoint{{method: http.MethodGet, pattern: []string{"tables", ":table", "export", ":action"}, run: tableExport}}
}

// tableExport is GET tables/{table}/export/{action}: the table's rows as CSV or XLSX,
// only for a reachable, authorized ExportAction of this very table.
func tableExport(c *endpointCtx) (any, error) {
	ctx := c.ctx()
	table, okTable := c.res.s.ReachableTable(ctx, c.arg(0))
	action, okAction := c.res.s.ReachableAction(ctx, c.arg(1))
	if !okTable || !okAction || action.specMap()["type"] != "custom" || action.specMap()["handler"] != ExportHandler || !table.HasHeaderOrBulkAction(ctx, action.Name()) {
		return nil, notFound("Export not found on this table.")
	}
	params := bag(action.specMap()["params"])
	formats, _ := params["formats"].([]string)
	maxRows := toInt(params["maxRows"])
	query := c.queryParams(c.r.URL.Query())
	format, _ := query["format"].(string)
	if _, sent := query["format"]; !sent && len(formats) > 0 {
		format = formats[0]
	}
	if !slices.Contains(formats, format) {
		return nil, unprocessable(ctx.Trans("export.unknown_format", "format", format))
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
		return nil, unprocessable(ctx.Trans("export.too_many_rows", "count", thousands(count), "max", thousands(maxRows)))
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
		name = table.Name() + "-" + date.Now(c.r.Context()).In(ctx.location()).Format("2006-01-02")
	}
	name += "." + format
	rows := func(yield func([][]any) error) error {
		window := querydata.Window{Select: st.projectionTargets(), Records: st.table.typedRows()}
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
	write := func(w io.Writer) error { return writeCSV(w, headers, rows) }
	if format == ExportXLSX {
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		write = func(w io.Writer) error { return writeXLSX(w, headers, rows) }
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
		return nil, invalid(ValidationErrors{"ids": {"The ids field must be an array."}})
	}
	for i, id := range list {
		if s, ok := id.(string); !ok || s == "" {
			key := "ids." + strconv.Itoa(i)

			return nil, invalid(ValidationErrors{key: {"The " + key + " field must be an integer or a string."}})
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
func exportColumns(ctx *Ctx, table *TableBuilder, requested any) ([]*Column, error) {
	all := table.VisibleLeafColumns(ctx)
	list, isList := requested.([]any)
	if !isList {
		enabled := []*Column{}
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
	picked := []*Column{}
	for _, col := range all {
		if slices.Contains(list, any(col.Name())) {
			picked = append(picked, col)
		}
	}
	if len(picked) == 0 {
		return nil, unprocessable("None of the requested columns can be exported.")
	}

	return picked, nil
}

func exportHeaders(columns []*Column) []any {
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
func exportCells(ctx *Ctx, table *TableBuilder, columns []*Column, rows []Row, keyName string) [][]any {
	projected := projectRows(ctx, table, rows, keyName)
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
func exportCell(ctx *Ctx, col *Column, value any) any {
	if value == nil {
		return ""
	}
	if b, ok := value.(bool); col.KindName() == "boolean" || ok {
		truthy := b
		if !ok {
			truthy = slices.Contains([]string{"1", "true", "on", "yes"}, strings.ToLower(phpString(value))) || value == 1.0 || value == int64(1)
		}
		if truthy {
			return ctx.Trans("export.yes")
		}

		return ctx.Trans("export.no")
	}
	if s, ok := value.(string); ok || isNumber(value) {
		key := phpString(value)
		if col.KindName() == "badge" {
			if labels, ok := bag(col.KindMeta()["badge"])["labels"].(map[string]any); ok {
				if label, ok := labels[key].(string); ok {
					return label
				}
			}
		}
		for _, raw := range col.editOptions {
			option := bag(raw)
			if phpString(option["value"]) == key {
				if label, ok := option["label"].(string); ok {
					return label
				}
			}
		}
		if ok {
			return s
		}

		return value
	}
	if list, ok := value.([]any); ok {
		parts := make([]string, len(list))
		for i, v := range list {
			switch x := v.(type) {
			case bool:
				parts[i] = map[bool]string{true: "1", false: "0"}[x]
			default:
				parts[i] = phpString(x)
			}
		}

		return strings.Join(parts, ", ")
	}
	if t, ok := value.(time.Time); ok {
		return t.In(ctx.location()).Format(time.RFC3339)
	}

	return phpString(value)
}

func isNumber(v any) bool {
	switch x := v.(type) {
	case int, int64:
		return true
	case float64:
		return !math.IsInf(x, 0) && !math.IsNaN(x)
	}

	return false
}

type rowSource func(yield func([][]any) error) error

// writeCSV: UTF-8 BOM, comma separated, CRLF; formula-looking text gets an apostrophe.
func writeCSV(w io.Writer, headers []any, rows rowSource) error {
	buf := bufio.NewWriter(w)
	buf.WriteString("\ufeff" + csvLine(headers))
	err := rows(func(chunk [][]any) error {
		for _, cells := range chunk {
			buf.WriteString(csvLine(cells))
		}

		return buf.Flush()
	})
	if err != nil {
		return err
	}

	return buf.Flush()
}

func csvLine(cells []any) string {
	out := make([]string, len(cells))
	for i, cell := range cells {
		text := phpString(cell)
		if _, isString := cell.(string); isString && text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) {
			text = "'" + text
		}
		if strings.ContainsAny(text, "\",\r\n\t ") {
			text = `"` + strings.ReplaceAll(text, `"`, `""`) + `"`
		}
		out[i] = text
	}

	return strings.Join(out, ",") + "\r\n"
}

const (
	xmlHead = "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?>\n"
	xMain   = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
	xRel    = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	xPkgRel = "http://schemas.openxmlformats.org/package/2006/relationships"
	xCT     = "application/vnd.openxmlformats-officedocument.spreadsheetml"
)

var xlsxParts = [][2]string{
	{"[Content_Types].xml", xmlHead + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="` + xCT + `.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="` + xCT + `.worksheet+xml"/><Override PartName="/xl/styles.xml" ContentType="` + xCT + `.styles+xml"/></Types>`},
	{"_rels/.rels", xmlHead + `<Relationships xmlns="` + xPkgRel + `"><Relationship Id="rId1" Type="` + xRel + `/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
	{"xl/workbook.xml", xmlHead + `<workbook xmlns="` + xMain + `" xmlns:r="` + xRel + `"><sheets><sheet name="Sheet1" sheetId="1" r:id="rId1"/></sheets></workbook>`},
	{"xl/_rels/workbook.xml.rels", xmlHead + `<Relationships xmlns="` + xPkgRel + `"><Relationship Id="rId1" Type="` + xRel + `/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Type="` + xRel + `/styles" Target="styles.xml"/></Relationships>`},
	{"xl/styles.xml", xmlHead + `<styleSheet xmlns="` + xMain + `"><fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts><fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/></cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`},
}

// writeXLSX is a single-sheet workbook: inline strings, numeric values, a prominent pinned header.
func writeXLSX(w io.Writer, headers []any, rows rowSource) error {
	archive := zip.NewWriter(w)
	for _, part := range xlsxParts {
		f, err := archive.Create(part[0])
		if err != nil {
			return err
		}
		if _, err := io.WriteString(f, part[1]); err != nil {
			return err
		}
	}
	sheet, err := archive.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		return err
	}
	io.WriteString(sheet, xmlHead+`<worksheet xmlns="`+xMain+`"><sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><sheetData>`+rowXML(headers, ` s="1"`))
	err = rows(func(chunk [][]any) error {
		for _, cells := range chunk {
			if _, err := io.WriteString(sheet, rowXML(cells, "")); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return err
	}
	io.WriteString(sheet, "</sheetData></worksheet>")

	return archive.Close()
}

func rowXML(cells []any, style string) string {
	var b strings.Builder
	b.WriteString("<row>")
	for _, cell := range cells {
		if isNumber(cell) {
			fmt.Fprintf(&b, "<c%s><v>%s</v></c>", style, phpString(cell))
		} else {
			fmt.Fprintf(&b, `<c%s t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, style, xmlText(phpString(cell)))
		}
	}
	b.WriteString("</row>")

	return b.String()
}

func xmlText(value string) string {
	var b strings.Builder
	n := 0
	for _, r := range value {
		if n >= 32767 {
			break
		}
		valid := r == '\t' || r == '\n' || r == '\r' || (r >= 0x20 && r <= 0xD7FF) || (r >= 0xE000 && r <= 0xFFFD) || r >= 0x10000
		if !valid || r == utf8.RuneError {
			continue
		}
		n++
		b.WriteRune(r)
	}

	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;").Replace(b.String())
}
