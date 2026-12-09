package panel

import "fmt"

import "go.feluqa.numerimondes.com/data"

// Target is a column a query reads: an own column, or one of a related record.
type Target struct {
	Field   string
	Related *data.RelatedColumn
	// Table is the table's own name (TableSource.Table) for related subqueries;
	// empty lets the driver read it from the query.
	Table string
}

// Clause is one condition ANDed onto a query. Op is =, >=, <=, in, contains or
// dateLte; = nil means IS NULL and a nil in an in list matches null cells too.
type Clause struct {
	Target
	Op    string
	Value any
}

// Window is one page of rows: Offset/Limit, and the columns to select. An empty
// Select reads every column (server-side lookups that never reach the browser).
type Window struct {
	Offset int
	Limit  int
	Select []Target
	// Records asks a model table's driver to attach each row's typed record,
	// for callbacks typed on the model; other drivers ignore it.
	Records bool
}

// QueryDriver is what the server asks of the host's query type (Eloquent's role in
// PHP). Every step returns a new query. Field names reaching it are whitelisted
// against the declared columns and filters.
type QueryDriver interface {
	Where(query any, clause Clause) (any, error)
	// SearchAny narrows to rows where any target contains text.
	SearchAny(query any, targets []Target, text string) (any, error)
	OrderBy(query any, target Target, dir string) (any, error)
	Count(ctx *Ctx, query any) (int, error)
	Rows(ctx *Ctx, query any, window Window) ([]Row, error)
	// Update writes values to the row with this key (reorder).
	Update(ctx *Ctx, query any, key any, values Row) error
	// Aggregate is SUM/AVG/MIN/MAX of target over query; nil over no rows (sum: 0).
	Aggregate(ctx *Ctx, query any, fn string, target Target) (any, error)
	// KeyName is the record key column.
	KeyName() string
}

func pageWindow(page, perPage int) Window {
	return Window{Offset: (max(page, 1) - 1) * perPage, Limit: perPage}
}

func errDriver(endpoint string) error {
	return fmt.Errorf("panel: %s needs a QueryDriver: set Panel.Driver or Table.Driver", endpoint)
}
