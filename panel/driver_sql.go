package panel

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	querydata "go.feluqa.numerimondes.com/data"
	"go.laravel.com/db"
)

// SQLDriver runs table queries built with db.Table on the request's connection.
// The rows a table reads are projected: only the key, the visible columns and
// the foreign keys of related columns are selected, never every column.
type SQLDriver struct {
	// Key is the record key column; default "id".
	Key string
}

// DefaultDriver is the driver a panel uses when it names none.
var DefaultDriver querydata.QueryDriver = SQLDriver{}

// KeyName implements querydata.QueryDriver.
func (d SQLDriver) KeyName() string {
	if d.Key == "" {
		return "id"
	}

	return d.Key
}

func asQuery(query any) (*db.Query, error) {
	q, ok := query.(*db.Query)
	if !ok || q == nil {
		return nil, fmt.Errorf("panel: SQLDriver needs a *db.Query from the table's Query, got %T", query)
	}

	return q, nil
}

// Where implements querydata.QueryDriver.
func (d SQLDriver) Where(query any, clause querydata.Clause) (any, error) {
	q, err := asQuery(query)
	if err != nil {
		return nil, err
	}
	if clause.Related != nil {
		sub, err := d.relatedMatch(q, clause.Target, func(sub *db.Query, column string) *db.Query {
			return applyClause(sub, column, clause.Op, clause.Value)
		})
		if err != nil {
			return nil, err
		}

		return q.WhereExists(sub), nil
	}

	return applyClause(q, clause.Field, clause.Op, clause.Value), nil
}

func applyClause(q *db.Query, column, op string, value any) *db.Query {
	switch op {
	case ">=":
		return q.WhereGe(column, value)
	case "<=":
		return q.WhereLe(column, value)
	case "contains":
		return querydata.Contains(q, column, fmt.Sprint(value))
	case "dateLte":
		return q.WhereDate(column, "<=", value)
	case "in":
		return whereIn(q, column, asList(value))
	}
	if value == nil {
		return q.WhereNull(column)
	}

	return q.WhereEq(column, value)
}

func whereIn(q *db.Query, column string, values []any) *db.Query {
	present := []any{}
	null := false
	for _, v := range values {
		if v == nil {
			null = true
		} else {
			present = append(present, v)
		}
	}
	if !null {
		return q.WhereIn(column, present)
	}

	return q.WhereGroup(func(g *db.Query) *db.Query {
		return g.WhereIn(column, present).OrWhereGroup(func(n *db.Query) *db.Query { return n.WhereNull(column) })
	})
}

// SearchAny implements querydata.QueryDriver.
func (d SQLDriver) SearchAny(query any, targets []querydata.Target, text string) (any, error) {
	q, err := asQuery(query)
	if err != nil {
		return nil, err
	}
	related := map[int]bool{}
	for i, target := range targets {
		if target.Related == nil {
			continue
		}
		if target.Table == "" {
			return nil, fmt.Errorf("panel: related column %q: set Table.Source so the driver knows the table", target.Field)
		}
		related[i] = true
	}

	return q.WhereGroupOn(func(conn *db.DB, g *db.Query) *db.Query {
		for i, target := range targets {
			if !related[i] {
				g = querydata.ContainsOn(conn, g, true, target.Field, text)

				continue
			}
			sub, _ := d.relatedMatch(q, target, func(sub *db.Query, column string) *db.Query {
				return querydata.ContainsOn(conn, sub, false, column, text)
			})
			g = g.OrWhereGroup(func(e *db.Query) *db.Query { return e.WhereExists(sub) })
		}

		return g
	}), nil
}

// OrderBy implements querydata.QueryDriver; a related column sorts by a correlated subquery.
func (d SQLDriver) OrderBy(query any, target querydata.Target, dir string) (any, error) {
	q, err := asQuery(query)
	if err != nil {
		return nil, err
	}
	if target.Related == nil {
		if dir == "desc" {
			return q.OrderByDesc(target.Field), nil
		}

		return q.OrderBy(target.Field), nil
	}
	sub, err := d.relatedMatch(q, target, func(sub *db.Query, column string) *db.Query {
		return sub.Select(column).Limit(1)
	})
	if err != nil {
		return nil, err
	}
	if dir == "desc" {
		return q.OrderBySubDesc(sub), nil
	}

	return q.OrderBySub(sub), nil
}

// relatedMatch is the related table correlated to the outer row, shaped by then.
func (d SQLDriver) relatedMatch(_ *db.Query, target querydata.Target, then func(sub *db.Query, column string) *db.Query) (*db.Query, error) {
	rel := target.Related
	local := target.Table
	if local == "" {
		return nil, fmt.Errorf("panel: related column %q: set Table.Source so the driver knows the table", target.Field)
	}
	sub := db.Table(rel.Table)
	if rel.HasOne {
		sub = sub.WhereColumn(rel.Table+"."+rel.ForeignKey, "=", local+"."+rel.OwnerKey)
	} else {
		sub = sub.WhereColumn(rel.Table+"."+rel.OwnerKey, "=", local+"."+rel.ForeignKey)
	}

	return then(sub, rel.Table+"."+rel.Column), nil
}

// Count implements querydata.QueryDriver.
func (d SQLDriver) Count(ctx context.Context, query any) (int, error) {
	q, err := asQuery(query)
	if err != nil {
		return 0, err
	}

	return q.Count(ctx)
}

// Rows implements QueryDriver: the projection, then related values in one whereIn each.
func (d SQLDriver) Rows(ctx context.Context, query any, window querydata.Window) ([]Row, error) {
	q, err := asQuery(query)
	if err != nil {
		return nil, err
	}
	if len(window.Select) > 0 {
		q = q.Select(d.projection(window.Select)...)
	}
	if window.Limit > 0 {
		q = q.Offset(window.Offset).Limit(window.Limit)
	}
	rows, err := scanQuery(ctx, q)
	if err != nil {
		return nil, err
	}
	for _, target := range window.Select {
		if target.Related != nil {
			if err := d.loadRelated(ctx, rows, target); err != nil {
				return nil, err
			}
		}
	}

	return rows, nil
}

func (d SQLDriver) projection(targets []querydata.Target) []string {
	columns := []string{d.KeyName()}
	add := func(column string) {
		if column != "" && !slices.Contains(columns, column) {
			columns = append(columns, column)
		}
	}
	for _, target := range targets {
		switch {
		case target.Related != nil && target.Related.HasOne:
			add(target.Related.OwnerKey)
		case target.Related != nil:
			add(target.Related.ForeignKey)
		case !strings.Contains(target.Field, "."):
			add(target.Field)
		default:
			// A JSON path reads its whole column.
			add(strings.SplitN(target.Field, ".", 2)[0])
		}
	}

	return columns
}

func (d SQLDriver) loadRelated(ctx context.Context, rows []Row, target querydata.Target) error {
	rel := target.Related
	localKey, remoteKey := rel.ForeignKey, rel.OwnerKey
	if rel.HasOne {
		localKey, remoteKey = rel.OwnerKey, rel.ForeignKey
	}
	keys := []any{}
	for _, row := range rows {
		if v := row[localKey]; v != nil && !slices.Contains(keys, v) {
			keys = append(keys, v)
		}
	}
	values := map[string]any{}
	if len(keys) > 0 {
		related, err := scanQuery(ctx, db.Table(rel.Table).Select(remoteKey, rel.Column).WhereIn(remoteKey, keys))
		if err != nil {
			return err
		}
		for _, r := range related {
			values[fmt.Sprint(r[remoteKey])] = r[rel.Column]
		}
	}
	for _, row := range rows {
		var value any
		if k := row[localKey]; k != nil {
			value = values[fmt.Sprint(k)]
		}
		querydata.Set(row, target.Field, value)
	}

	return nil
}

// Update implements querydata.QueryDriver.
func (d SQLDriver) Update(ctx context.Context, query any, key any, values map[string]any) error {
	q, err := asQuery(query)
	if err != nil {
		return err
	}
	_, err = q.WhereEq(d.KeyName(), key).Update(ctx, db.Values(values))

	return err
}

// Aggregate implements querydata.QueryDriver.
func (d SQLDriver) Aggregate(ctx context.Context, query any, fn string, target querydata.Target) (any, error) {
	q, err := asQuery(query)
	if err != nil {
		return nil, err
	}
	var value any
	switch fn {
	case "sum":
		value, err = q.Sum[any](ctx, target.Field)
	case "avg":
		value, err = q.Avg[any](ctx, target.Field)
	case "min":
		value, err = q.Min[any](ctx, target.Field)
	case "max":
		value, err = q.Max[any](ctx, target.Field)
	default:
		return nil, fmt.Errorf("panel: unknown aggregate %q", fn)
	}

	return scalarValue(value), err
}

// scanQuery runs q and scans every row into a map; text comes back as strings.
func scanQuery(ctx context.Context, q *db.Query) ([]Row, error) {
	statement, args, err := q.ToSQL(ctx)
	if err != nil {
		return nil, err
	}
	result, err := db.From(ctx).QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer result.Close()

	return scanRows(result)
}

func scanRows(result *sql.Rows) ([]Row, error) {
	columns, err := result.Columns()
	if err != nil {
		return nil, err
	}
	rows := []Row{}
	for result.Next() {
		values := make([]any, len(columns))
		pointers := make([]any, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := result.Scan(pointers...); err != nil {
			return nil, err
		}
		row := Row{}
		for i, column := range columns {
			row[column] = scalarValue(values[i])
		}
		rows = append(rows, row)
	}

	return rows, result.Err()
}

func scalarValue(value any) any {
	if b, ok := value.([]byte); ok {
		return string(b)
	}

	return value
}

// SQLSoftDeletes is SoftDeleteDriver over a deleted_at column of Table.
type SQLSoftDeletes struct {
	Table string
	// Column defaults to deleted_at; Key to id.
	Column string
	Key    string
}

func (s SQLSoftDeletes) column() string {
	if s.Column == "" {
		return "deleted_at"
	}

	return s.Column
}

func (s SQLSoftDeletes) key() string {
	if s.Key == "" {
		return "id"
	}

	return s.Key
}

// Active implements SoftDeleteDriver.
func (s SQLSoftDeletes) Active(_ *Ctx, query any) (any, error) {
	q, err := asQuery(query)
	if err != nil {
		return nil, err
	}

	return q.WhereNull(s.column()), nil
}

// Trashed implements SoftDeleteDriver.
func (s SQLSoftDeletes) Trashed(_ *Ctx, query any) (any, error) {
	q, err := asQuery(query)
	if err != nil {
		return nil, err
	}

	return q.WhereNotNull(s.column()), nil
}

// WithTrashed implements SoftDeleteDriver.
func (s SQLSoftDeletes) WithTrashed(_ *Ctx, query any) (any, error) { return query, nil }

// Restore implements SoftDeleteDriver.
func (s SQLSoftDeletes) Restore(ctx *Ctx, keys []any) error {
	_, err := db.Table(s.Table).WhereIn(s.key(), keys).Update(ctx, db.Values{s.column(): nil})

	return err
}

// ForceDelete implements SoftDeleteDriver.
func (s SQLSoftDeletes) ForceDelete(ctx *Ctx, keys []any) error {
	_, err := db.Table(s.Table).WhereIn(s.key(), keys).Delete(ctx)

	return err
}
