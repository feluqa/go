package tables

// ColumnExport configures how a table column appears in an exported file.
type ColumnExport struct {
	Label    string
	As       func(value any, row map[string]any) any
	Disabled bool
}
