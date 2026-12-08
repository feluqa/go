// Package permissions exposes Spatie's Laravel Go permission package through
// Feluqa's public module path.
package permissions

import (
	"context"

	spatie "github.com/spatie/laravel-permission-go"
)

type (
	Config         = spatie.Config
	Package        = spatie.Package[spatie.Role, spatie.Permission]
	Registrar      = spatie.Registrar[spatie.Role, spatie.Permission]
	User           = spatie.User[spatie.Role, spatie.Permission]
	Role           = spatie.Role
	Permission     = spatie.Permission
	Ref            = spatie.Ref
	Subject        = spatie.Subject
	ResolveSubject = spatie.ResolveSubject
	Authorization  = spatie.Authorization[spatie.Role, spatie.Permission]
)

func New(configure ...func(*Config)) *Package { return spatie.New(configure...) }

func From(ctx context.Context) *Registrar { return spatie.From(ctx) }

func Name(name string) Ref { return spatie.Name(name) }

func ID(id any) Ref { return spatie.ID(id) }

func FromModel(grant spatie.Grant) Ref { return spatie.FromModel(grant) }

func For[M any](ctx context.Context, subject *M, guard ...string) (*User, error) {
	return spatie.For(ctx, subject, guard...)
}

func AssignRole[M any](ctx context.Context, subject *M, refs ...Ref) error {
	return spatie.AssignRole(ctx, subject, refs...)
}

func HasRole[M any](ctx context.Context, subject *M, ref Ref) (bool, error) {
	return spatie.HasRole(ctx, subject, ref)
}

func HasPermissionTo[M any](ctx context.Context, subject *M, ref Ref) (bool, error) {
	return spatie.HasPermissionTo(ctx, subject, ref)
}

func CheckPermissionTo[M any](ctx context.Context, subject *M, ref Ref) (bool, error) {
	return spatie.CheckPermissionTo(ctx, subject, ref)
}

func Can[M any](ctx context.Context, subject *M, ref Ref) (bool, error) {
	return spatie.Can(ctx, subject, ref)
}

func Authorize(resolve ResolveSubject) Authorization { return spatie.Authorize(resolve) }
