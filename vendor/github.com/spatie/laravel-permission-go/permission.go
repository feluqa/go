package permission

import (
	"context"
	"errors"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/db"
)

// Tables and Columns describe package-owned schema identifiers. A custom model
// declares its table through TableName and maps columns with its db tags.
type Tables struct{ Roles, Permissions, ModelRoles, ModelPermissions, RolePermissions string }
type Columns struct{ Key, Name, Guard, Team, ModelID, RoleID, PermissionID string }

type Config struct {
	Teams        bool
	Wildcard     bool
	Events       bool
	DefaultGuard string
	Tables       Tables
	Columns      Columns
	Matcher      Matcher
	Before       func(context.Context, Subject, Ref) (handled, allowed bool, err error)
	// TeamResolver derives a trusted team from a context, never a process global.
	TeamResolver func(context.Context) string
	// Migrate replaces the built-in schema, including custom model columns/keys.
	Migrate func(context.Context) error
}

func defaults() Config {
	return Config{DefaultGuard: "web", Tables: Tables{"roles", "permissions", "model_has_roles", "model_has_permissions", "role_has_permissions"},
		Columns: Columns{"id", "name", "guard_name", "team_id", "model_id", "role_id", "permission_id"}, Matcher: WildcardPermission{}, TeamResolver: TeamID}
}

type Package[R RoleModel, P Grant] struct {
	models    Models[R, P]
	configure []func(*Config)
}
type Registrar[R RoleModel, P Grant] struct {
	models Models[R, P]
	config Config
}

func New(configure ...func(*Config)) *Package[Role, Permission] {
	return WithModels(defaultModels(), configure...)
}
func WithModels[R RoleModel, P Grant](models Models[R, P], configure ...func(*Config)) *Package[R, P] {
	return &Package[R, P]{models: models, configure: configure}
}

func (p *Package[R, P]) Register(app *laravel.Registrar) error {
	c := defaults()
	c.Teams = app.Env().Bool("PERMISSION_TEAMS", false)
	c.Wildcard = app.Env().Bool("PERMISSION_WILDCARD", false)
	c.Events = app.Env().Bool("PERMISSION_EVENTS", false)
	c.DefaultGuard = app.Env().String("PERMISSION_GUARD", "web")
	if err := app.Env().Err(); err != nil {
		return err
	}
	for _, configure := range p.configure {
		configure(&c)
	}
	if p.models.Roles == nil || p.models.Permissions == nil || p.models.CreateRole == nil || p.models.CreatePermission == nil || c.DefaultGuard == "" || c.Matcher == nil || c.TeamResolver == nil {
		return fmt.Errorf("%w: models, factories, guard, matcher and team resolver are required", ErrInvalid)
	}
	for _, name := range []string{c.Tables.Roles, c.Tables.Permissions, c.Tables.ModelRoles, c.Tables.ModelPermissions, c.Tables.RolePermissions, c.Columns.Key, c.Columns.Name, c.Columns.Guard, c.Columns.Team, c.Columns.ModelID, c.Columns.RoleID, c.Columns.PermissionID} {
		if !identifier(name) {
			return fmt.Errorf("%w: unsafe schema identifier %q", ErrInvalid, name)
		}
	}
	r := &Registrar[R, P]{models: p.models, config: c}
	app.Services(r)
	app.Commands(&createPermissionCommand[R, P]{registrar: r}, &createRoleCommand[R, P]{registrar: r}, &showCommand[R, P]{registrar: r})
	migrate := c.Migrate
	if migrate == nil {
		migrate = func(ctx context.Context) error { return createTables(ctx, c) }
	}
	app.Migrations(db.Migration{Name: "2026_12_02_000000_create_permission_tables", Run: migrate})
	return nil
}

func identifier(s string) bool {
	if s == "" {
		return false
	}
	for i, c := range s {
		if c != '_' && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (i == 0 || c < '0' || c > '9') {
			return false
		}
	}
	return true
}

func From(ctx context.Context) *Registrar[Role, Permission] { return FromModels[Role, Permission](ctx) }
func FromModels[R RoleModel, P Grant](ctx context.Context) *Registrar[R, P] {
	return laravel.ServicesOf[*Registrar[R, P]](ctx)
}

type teamKey struct{}

func WithTeam(ctx context.Context, team string) context.Context {
	return context.WithValue(ctx, teamKey{}, team)
}
func TeamID(ctx context.Context) string { team, _ := ctx.Value(teamKey{}).(string); return team }

// Subject identifies an authenticated application model. It does not authenticate
// anyone or prove membership of a team. Use a trusted resolver in middleware.
type Subject struct{ Type, ID, Guard string }
type User[R RoleModel, P Grant] struct {
	registrar *Registrar[R, P]
	subject   Subject
}

func (r *Registrar[R, P]) User(subject Subject) (*User[R, P], error) {
	if strings.TrimSpace(subject.Type) == "" || strings.TrimSpace(subject.ID) == "" {
		return nil, ErrInvalid
	}
	if subject.Guard == "" {
		subject.Guard = r.config.DefaultGuard
	}
	return &User[R, P]{registrar: r, subject: subject}, nil
}

func (r *Registrar[R, P]) team(ctx context.Context) string {
	if r.config.Teams {
		return r.config.TeamResolver(ctx)
	}
	return ""
}
func (r *Registrar[R, P]) guard(guard string) string {
	if guard == "" {
		return r.config.DefaultGuard
	}
	return guard
}

func (r *Registrar[R, P]) FindPermission(ctx context.Context, ref Ref, guard string) (P, error) {
	return find(ctx, r.models.Permissions(), ref, r.guard(guard), r.config.Columns)
}
func (r *Registrar[R, P]) FindRole(ctx context.Context, ref Ref, guard string) (R, error) {
	c := r.config.Columns
	q := r.models.Roles().WhereIn(c.Team, []string{"", r.team(ctx)}).OrderBy(c.Key)
	return find(ctx, q, ref, r.guard(guard), c)
}
func (r *Registrar[R, P]) CreatePermission(ctx context.Context, name, guard string) (P, error) {
	var zero P
	guard = r.guard(guard)
	if strings.TrimSpace(name) == "" {
		return zero, ErrInvalid
	}
	if r.config.Wildcard {
		if err := r.config.Matcher.Validate(name); err != nil {
			return zero, err
		}
	}
	if _, err := r.FindPermission(ctx, Name(name), guard); err == nil {
		return zero, ErrAlreadyExists
	} else if !errors.Is(err, ErrNotFound) {
		return zero, err
	}
	p, err := r.models.CreatePermission(ctx, name, guard)
	if db.IsUniqueViolation(err) {
		return zero, ErrAlreadyExists
	}
	return p, err
}

// CreateRole uses the current team. CreateGlobalRole creates a role assignable in
// any team, but each user's assignment is still scoped to the active team.
func (r *Registrar[R, P]) CreateRole(ctx context.Context, name, guard string) (R, error) {
	return r.createRole(ctx, name, guard, r.team(ctx))
}
func (r *Registrar[R, P]) CreateGlobalRole(ctx context.Context, name, guard string) (R, error) {
	return r.createRole(ctx, name, guard, "")
}
func (r *Registrar[R, P]) createRole(ctx context.Context, name, guard, team string) (R, error) {
	var zero R
	guard = r.guard(guard)
	if strings.TrimSpace(name) == "" {
		return zero, ErrInvalid
	}
	c := r.config.Columns
	if _, err := find(ctx, r.models.Roles().Where(c.Team, "=", team), Name(name), guard, c); err == nil {
		return zero, ErrAlreadyExists
	} else if !errors.Is(err, ErrNotFound) {
		return zero, err
	}
	role, err := r.models.CreateRole(ctx, name, guard, team)
	if db.IsUniqueViolation(err) {
		return zero, ErrAlreadyExists
	}
	return role, err
}
func (r *Registrar[R, P]) FindOrCreatePermission(ctx context.Context, name, guard string) (P, error) {
	p, err := r.FindPermission(ctx, Name(name), guard)
	if !errors.Is(err, ErrNotFound) {
		return p, err
	}
	p, err = r.CreatePermission(ctx, name, guard)
	if errors.Is(err, ErrAlreadyExists) {
		return r.FindPermission(ctx, Name(name), guard)
	}
	return p, err
}
func (r *Registrar[R, P]) FindOrCreateRole(ctx context.Context, name, guard string) (R, error) {
	role, err := r.FindRole(ctx, Name(name), guard)
	if !errors.Is(err, ErrNotFound) {
		return role, err
	}
	role, err = r.CreateRole(ctx, name, guard)
	if errors.Is(err, ErrAlreadyExists) {
		return r.FindRole(ctx, Name(name), guard)
	}
	return role, err
}
