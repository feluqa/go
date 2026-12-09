package data

import "context"

// Target is a database column read by a query.
type Target struct {
	Field   string
	Related *RelatedColumn
	Table   string
}

// Clause is one condition applied to a query.
type Clause struct {
	Target
	Op    string
	Value any
}

// Window describes a page of rows and the columns to select.
type Window struct {
	Offset  int
	Limit   int
	Select  []Target
	Records bool
}

// QueryDriver applies safe, declared query operations to a host's query type.
type QueryDriver interface {
	Where(query any, clause Clause) (any, error)
	SearchAny(query any, targets []Target, text string) (any, error)
	OrderBy(query any, target Target, dir string) (any, error)
	Count(ctx context.Context, query any) (int, error)
	Rows(ctx context.Context, query any, window Window) ([]map[string]any, error)
	Update(ctx context.Context, query any, key any, values map[string]any) error
	Aggregate(ctx context.Context, query any, fn string, target Target) (any, error)
	KeyName() string
}
