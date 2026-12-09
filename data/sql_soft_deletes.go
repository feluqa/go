package data

import (
	"context"
	"go.laravel.com/db"
)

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
func (s SQLSoftDeletes) Active(_ context.Context, query any) (any, error) {
	q, err := Query(query)
	if err != nil {
		return nil, err
	}

	return q.WhereNull(s.column()), nil
}

// Trashed implements SoftDeleteDriver.
func (s SQLSoftDeletes) Trashed(_ context.Context, query any) (any, error) {
	q, err := Query(query)
	if err != nil {
		return nil, err
	}

	return q.WhereNotNull(s.column()), nil
}

// WithTrashed implements SoftDeleteDriver.
func (s SQLSoftDeletes) WithTrashed(_ context.Context, query any) (any, error) { return query, nil }

// Restore implements SoftDeleteDriver.
func (s SQLSoftDeletes) Restore(ctx context.Context, keys []any) error {
	_, err := db.Table(s.Table).WhereIn(s.key(), keys).Update(ctx, db.Values{s.column(): nil})

	return err
}

// ForceDelete implements SoftDeleteDriver.
func (s SQLSoftDeletes) ForceDelete(ctx context.Context, keys []any) error {
	_, err := db.Table(s.Table).WhereIn(s.key(), keys).Delete(ctx)

	return err
}
