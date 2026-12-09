package tables

// Row is a projected table record keyed by column name.
type Row = map[string]any

// RowFunc computes a value from one projected row.
type RowFunc func(row Row) any
