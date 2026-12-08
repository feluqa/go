// Package permission associates Laravel Go models with roles and permissions.
package permission

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

var (
	ErrNotFound      = errors.New("role or permission does not exist")
	ErrAlreadyExists = errors.New("role or permission already exists")
	ErrGuardMismatch = errors.New("role or permission guard does not match")
	ErrInvalid       = errors.New("invalid permission configuration or identity")
	ErrWildcard      = errors.New("wildcard permission is not properly formatted")
)

// Grant is implemented by persisted role and permission models. Keys may be
// integers, UUIDs, ULIDs or strings supported by the application's database.
type Grant interface {
	GrantID() any
	GrantName() string
	GrantGuard() string
}

type RoleModel interface {
	Grant
	GrantTeam() string
}

type Permission struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	GuardName string `json:"guard_name"`
}

func (Permission) TableName() string    { return "permissions" }
func (p Permission) GrantID() any       { return p.ID }
func (p Permission) GrantName() string  { return p.Name }
func (p Permission) GrantGuard() string { return p.GuardName }

// Role's empty TeamID denotes a global role. Assignment team scope is separate.
type Role struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	GuardName string `json:"guard_name"`
	TeamID    string `json:"team_id"`
}

func (Role) TableName() string    { return "roles" }
func (r Role) GrantID() any       { return r.ID }
func (r Role) GrantName() string  { return r.Name }
func (r Role) GrantGuard() string { return r.GuardName }
func (r Role) GrantTeam() string  { return r.TeamID }

// Models binds actual application ORM types and factories to the registrar.
// Query callbacks preserve application scopes. Factories persist the model and
// supply application defaults, including custom keys and additional columns.
type Models[R RoleModel, P Grant] struct {
	Roles            func() *model.Builder[R]
	Permissions      func() *model.Builder[P]
	CreateRole       func(context.Context, string, string, string) (R, error)
	CreatePermission func(context.Context, string, string) (P, error)
}

func defaultModels() Models[Role, Permission] {
	return Models[Role, Permission]{
		Roles: model.Query[Role], Permissions: model.Query[Permission],
		CreateRole: func(ctx context.Context, name, guard, team string) (Role, error) {
			r := Role{Name: name, GuardName: guard, TeamID: team}
			err := model.Create(ctx, &r)
			return r, err
		},
		CreatePermission: func(ctx context.Context, name, guard string) (Permission, error) {
			p := Permission{Name: name, GuardName: guard}
			err := model.Create(ctx, &p)
			return p, err
		},
	}
}

// Ref distinguishes a name (including a numeric string) from a primary key.
// FromModel retains the expected guard, but always reloads the persisted record.
type Ref struct {
	name  string
	id    any
	guard string
	kind  string
}

func Name(name string) Ref  { return Ref{name: name} }
func ID(id any) Ref         { return Ref{id: id} }
func (r Ref) Name() string  { return r.name }
func (r Ref) ID() any       { return r.id }
func (r Ref) Guard() string { return r.guard }
func FromModel(model Grant) Ref {
	kind := "permission"
	if _, ok := model.(RoleModel); ok {
		kind = "role"
	}
	return Ref{id: model.GrantID(), guard: model.GrantGuard(), kind: kind}
}

func find[T Grant](ctx context.Context, q *model.Builder[T], ref Ref, guard string, c Columns) (T, error) {
	var zero T
	kind := "permission"
	if _, ok := any(zero).(RoleModel); ok {
		kind = "role"
	}
	if ref.kind != "" && ref.kind != kind {
		return zero, fmt.Errorf("%w: expected %s, got %s", ErrInvalid, kind, ref.kind)
	}
	if ref.guard != "" && ref.guard != guard {
		return zero, ErrGuardMismatch
	}
	q = q.Where(c.Guard, "=", guard)
	if ref.id != nil {
		q = q.Where(c.Key, "=", ref.id)
	} else {
		q = q.Where(c.Name, "=", ref.name)
	}
	value, err := q.First(ctx)
	var missing *db.NotFoundError
	if errors.As(err, &missing) {
		return zero, fmt.Errorf("%w: %v", ErrNotFound, ref)
	}
	return value, err
}
