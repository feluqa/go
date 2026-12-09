package actions

// Export formats supported by the table export action.
const (
	ExportCSV  = "csv"
	ExportXLSX = "xlsx"
)

// ExportHandler is the client handler the export dialog registers under.
const ExportHandler = "feluqa.export"

// ExportOpts configures a panel's table export action.
type ExportOpts struct {
	// Formats offered, the first preselected (default csv, xlsx).
	Formats []string
	// Filename without extension; defaults to the table name and date.
	Filename string
	// MaxRows refuses a larger export (default 50 000).
	MaxRows int
	Name    string
}
