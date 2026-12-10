package tables

import (
	"archive/zip"
	"bufio"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.feluqa.numerimondes.com/support/format"
)

// ColumnExport configures how a table column appears in an exported file.
type ColumnExport struct {
	Label    string
	As       func(value any, row map[string]any) any
	Disabled bool
}

// ExportValueOptions describes the display metadata needed to turn one raw
// table value into its file representation.
type ExportValueOptions struct {
	Kind        string
	BadgeLabels map[string]any
	Choices     []ExportChoice
	Location    *time.Location
	Yes, No     string
}

// ExportChoice is a label/value pair for a select-like column.
type ExportChoice struct{ Value, Label any }

// ExportValue converts a raw table value to the value written to an export.
// Numbers remain numeric; display values use the supplied labels.
func ExportValue(value any, options ExportValueOptions) any {
	if value == nil {
		return ""
	}
	if b, ok := value.(bool); options.Kind == "boolean" || ok {
		truthy := b
		if !ok {
			truthy = slices.Contains([]string{"1", "true", "on", "yes"}, strings.ToLower(format.ToString(value))) || value == 1.0 || value == int64(1)
		}
		if truthy {
			return options.Yes
		}
		return options.No
	}
	if s, ok := value.(string); ok || IsNumber(value) {
		key := format.ToString(value)
		if options.Kind == "badge" {
			if label, ok := options.BadgeLabels[key].(string); ok {
				return label
			}
		}
		for _, choice := range options.Choices {
			if format.ToString(choice.Value) == key {
				if label, ok := choice.Label.(string); ok {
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
		for i, entry := range list {
			if b, ok := entry.(bool); ok {
				if b {
					parts[i] = "1"
				} else {
					parts[i] = "0"
				}
			} else {
				parts[i] = format.ToString(entry)
			}
		}
		return strings.Join(parts, ", ")
	}
	if stamp, ok := value.(time.Time); ok {
		if options.Location != nil {
			stamp = stamp.In(options.Location)
		}
		return stamp.Format(time.RFC3339)
	}
	return format.ToString(value)
}

// Page is one page of table data as serialized for the frontend.
type Page struct {
	Data      []map[string]any `json:"data"`
	Total     *int             `json:"total,omitempty"`
	HasMore   *bool            `json:"hasMore,omitempty"`
	Page      int              `json:"page"`
	PerPage   int              `json:"perPage"`
	TabCounts map[string]int   `json:"tabCounts,omitempty"`
	Summaries map[string][]any `json:"summaries,omitempty"`
}

// Wire returns the table page payload consumed by the frontend.
func (p *Page) Wire() map[string]any {
	out := map[string]any{"data": p.Data, "page": p.Page, "perPage": p.PerPage}
	if p.Total != nil {
		out["total"] = *p.Total
	}
	if p.HasMore != nil {
		out["hasMore"] = *p.HasMore
	}
	if p.TabCounts != nil {
		out["tabCounts"] = p.TabCounts
	}
	if p.Summaries != nil {
		out["summaries"] = p.Summaries
	}
	return out
}

// RowStream yields chunks of export rows, allowing large exports to stay bounded in memory.
type RowStream func(yield func([][]any) error) error

// WriteCSV streams a UTF-8 BOM CSV; formula-looking text is prefixed with an apostrophe.
func WriteCSV(w io.Writer, headers []any, rows RowStream, stringify func(any) string) error {
	buf := bufio.NewWriter(w)
	_, _ = buf.WriteString("\ufeff" + csvLine(headers, stringify))
	err := rows(func(chunk [][]any) error {
		for _, cells := range chunk {
			if _, err := buf.WriteString(csvLine(cells, stringify)); err != nil {
				return err
			}
		}
		return buf.Flush()
	})
	if err != nil {
		return err
	}
	return buf.Flush()
}

func csvLine(cells []any, stringify func(any) string) string {
	out := make([]string, len(cells))
	for i, cell := range cells {
		text := stringify(cell)
		if _, ok := cell.(string); ok && text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) {
			text = "'" + text
		}
		if strings.ContainsAny(text, ",\r\n\t \"") {
			text = `"` + strings.ReplaceAll(text, `"`, `""`) + `"`
		}
		out[i] = text
	}
	return strings.Join(out, ",") + "\r\n"
}

const xmlHead = "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?>\n"
const xMain = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
const xRel = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
const xPkgRel = "http://schemas.openxmlformats.org/package/2006/relationships"
const xCT = "application/vnd.openxmlformats-officedocument.spreadsheetml"

var xlsxParts = [][2]string{
	{"[Content_Types].xml", xmlHead + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="` + xCT + `.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="` + xCT + `.worksheet+xml"/><Override PartName="/xl/styles.xml" ContentType="` + xCT + `.styles+xml"/></Types>`},
	{"_rels/.rels", xmlHead + `<Relationships xmlns="` + xPkgRel + `"><Relationship Id="rId1" Type="` + xRel + `/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
	{"xl/workbook.xml", xmlHead + `<workbook xmlns="` + xMain + `" xmlns:r="` + xRel + `"><sheets><sheet name="Sheet1" sheetId="1" r:id="rId1"/></sheets></workbook>`},
	{"xl/_rels/workbook.xml.rels", xmlHead + `<Relationships xmlns="` + xPkgRel + `"><Relationship Id="rId1" Type="` + xRel + `/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Type="` + xRel + `/styles" Target="styles.xml"/></Relationships>`},
	{"xl/styles.xml", xmlHead + `<styleSheet xmlns="` + xMain + `"><fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts><fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/></cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`},
}

// WriteXLSX streams a single-sheet workbook with inline text cells.
func WriteXLSX(w io.Writer, headers []any, rows RowStream, stringify func(any) string) error {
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
	if _, err := io.WriteString(sheet, xmlHead+`<worksheet xmlns="`+xMain+`"><sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><sheetData>`+rowXML(headers, ` s="1"`, stringify)); err != nil {
		return err
	}
	if err := rows(func(chunk [][]any) error {
		for _, cells := range chunk {
			if _, err := io.WriteString(sheet, rowXML(cells, "", stringify)); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if _, err := io.WriteString(sheet, "</sheetData></worksheet>"); err != nil {
		return err
	}
	return archive.Close()
}

func rowXML(cells []any, style string, stringify func(any) string) string {
	var b strings.Builder
	b.WriteString("<row>")
	for _, cell := range cells {
		if IsNumber(cell) {
			fmt.Fprintf(&b, "<c%s><v>%s</v></c>", style, stringify(cell))
		} else {
			fmt.Fprintf(&b, `<c%s t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, style, xmlText(stringify(cell)))
		}
	}
	b.WriteString("</row>")
	return b.String()
}

// IsNumber reports whether a value is supported as an XLSX numeric cell.
func IsNumber(v any) bool {
	switch x := v.(type) {
	case int, int64:
		return true
	case float64:
		return !math.IsInf(x, 0) && !math.IsNaN(x)
	}
	return false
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
