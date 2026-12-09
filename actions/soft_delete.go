package actions

import "context"

// SoftDeleteDriver exposes the scopes and mutations needed by soft-delete actions.
type SoftDeleteDriver interface {
	Active(ctx context.Context, query any) (any, error)
	Trashed(ctx context.Context, query any) (any, error)
	WithTrashed(ctx context.Context, query any) (any, error)
	Restore(ctx context.Context, keys []any) error
	ForceDelete(ctx context.Context, keys []any) error
}
