package tables

import (
	"go.feluqa.numerimondes.com/support/format"
)

// ProjectionColumn describes one client-facing column without depending on the
// panel builder that produced it.
type ProjectionColumn struct {
	Name        string
	Link        func(Row) any
	Resolve     func(Row) any
	Tooltip     RowFunc
	Description RowFunc
}

// RowProjection is the allowlist and callback set used to shape driver rows for
// a table response. The key and record URL are optional.
type RowProjection struct {
	Key       string
	Group     string
	Columns   []ProjectionColumn
	Metadata  []ProjectionColumn
	RecordURL func(Row) string
}

// ProjectRows creates client rows from driver output. It intentionally only
// copies the key, declared columns, group value, and derived display metadata.
func ProjectRows(rows []Row, projection RowProjection) []Row {
	out := make([]Row, len(rows))
	for i, row := range rows {
		projected := Row{}
		if key := row[projection.Key]; projection.Key != "" && key != nil {
			projected[projection.Key] = key
			projected["_key"] = key
		}
		for _, col := range projection.Columns {
			var value any
			switch {
			case col.Link != nil:
				value = col.Link(row)
			case col.Resolve != nil:
				value = col.Resolve(row)
			}
			projected[col.Name] = value
		}
		if projection.Group != "" && projected[projection.Group] == nil {
			projected[projection.Group] = row[projection.Group]
		}
		if projection.RecordURL != nil {
			projected["_recordUrl"] = projection.RecordURL(row)
		}
		projectMetadata(projected, "_tooltips", projection.Metadata, row, func(col ProjectionColumn) RowFunc { return col.Tooltip })
		projectMetadata(projected, "_descriptions", projection.Metadata, row, func(col ProjectionColumn) RowFunc { return col.Description })
		out[i] = projected
	}
	return out
}

func projectMetadata(target Row, key string, columns []ProjectionColumn, row Row, selectFn func(ProjectionColumn) RowFunc) {
	values := map[string]any{}
	for _, col := range columns {
		fn := selectFn(col)
		if fn == nil {
			continue
		}
		switch value := fn(row).(type) {
		case string:
			if value != "" {
				values[col.Name] = value
			}
		case float64, int, int64, bool:
			values[col.Name] = format.ToString(value)
		}
	}
	if len(values) > 0 {
		target[key] = values
	}
}
