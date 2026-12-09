package tables

import "go.feluqa.numerimondes.com/data"

// PageWindow converts one-based table pagination to a query window.
func PageWindow(page, perPage int) data.Window {
	return data.Window{Offset: (max(page, 1) - 1) * perPage, Limit: perPage}
}
