package permission

import (
	"context"
	"fmt"
	"reflect"

	"go.laravel.com/model"
)

// For returns grants for a saved application model, using its native primary key
// and morph name. PermissionGuard() string may override the default guard.
func For[M any](ctx context.Context, subject *M, guard ...string) (*User[Role, Permission], error) {
	return From(ctx).For(subject, guard...)
}

// AssignRole assigns roles to a saved model in the context's current team.
// The model's PermissionGuard or the configured default selects the guard.
// Use For for an explicit guard or a registrar with custom models.
func AssignRole[M any](ctx context.Context, subject *M, refs ...Ref) error {
	user, err := For(ctx, subject)
	if err != nil {
		return err
	}
	return user.AssignRole(ctx, refs...)
}

// HasRole checks a saved model's scoped role membership.
func HasRole[M any](ctx context.Context, subject *M, ref Ref) (bool, error) {
	user, err := For(ctx, subject)
	if err != nil {
		return false, err
	}
	return user.HasRole(ctx, ref)
}

// HasPermissionTo checks stored grants without the Before authorization hook.
// Unknown exact permissions return ErrNotFound, matching User.HasPermissionTo.
func HasPermissionTo[M any](ctx context.Context, subject *M, ref Ref) (bool, error) {
	user, err := For(ctx, subject)
	if err != nil {
		return false, err
	}
	return user.HasPermissionTo(ctx, ref)
}

// CheckPermissionTo denies unknown permissions without swallowing I/O errors.
func CheckPermissionTo[M any](ctx context.Context, subject *M, ref Ref) (bool, error) {
	user, err := For(ctx, subject)
	if err != nil {
		return false, err
	}
	return user.CheckPermissionTo(ctx, ref)
}

// Can authorizes a saved model, including the configured Before hook.
// A saved model does not authenticate anyone.
func Can[M any](ctx context.Context, subject *M, ref Ref) (bool, error) {
	user, err := For(ctx, subject)
	if err != nil {
		return false, err
	}
	return user.Can(ctx, ref)
}

// For binds a registrar's custom role and permission models to a saved subject.
// An explicit guard overrides PermissionGuard and the configured default.
func (r *Registrar[R, P]) For[M any](subject *M, guard ...string) (*User[R, P], error) {
	if subject == nil {
		return nil, fmt.Errorf("%w: a saved model is required", ErrInvalid)
	}
	key := model.Keys([]M{*subject})[0]
	if key == nil || reflect.ValueOf(key).IsZero() {
		return nil, fmt.Errorf("%w: model must have a saved primary key", ErrInvalid)
	}
	selected := ""
	if provider, ok := any(subject).(interface{ PermissionGuard() string }); ok {
		selected = provider.PermissionGuard()
	}
	if len(guard) > 0 {
		selected = guard[0]
	}
	return r.User(Subject{Type: model.MorphName[M](), ID: fmt.Sprint(key), Guard: selected})
}

// RoleScope constrains a native roles relationship to the subject's guard,
// current team and configured custom model scopes. Use it with LoadQuery or
// WithQuery rather than loading an unscoped roles relationship.
func (u *User[R, P]) RoleScope(ctx context.Context) func(*model.Builder[R]) *model.Builder[R] {
	r, c := u.registrar, u.registrar.config.Columns
	visible := r.models.Roles().Where(c.Guard, "=", u.subject.Guard).
		WhereIn(c.Team, []string{"", r.team(ctx)}).Select(c.Key)
	return func(q *model.Builder[R]) *model.Builder[R] {
		return q.WhereIn(c.Key, visible).
			Where(r.config.Tables.ModelRoles+"."+c.Guard, "=", u.subject.Guard).
			Where(r.config.Tables.ModelRoles+"."+c.Team, "=", r.team(ctx))
	}
}

// DirectPermissionScope constrains a native permissions relationship to direct
// grants in the subject's guard and current team, including custom model scopes.
func (u *User[R, P]) DirectPermissionScope(ctx context.Context) func(*model.Builder[P]) *model.Builder[P] {
	r, c := u.registrar, u.registrar.config.Columns
	visible := r.models.Permissions().Where(c.Guard, "=", u.subject.Guard).Select(c.Key)
	return func(q *model.Builder[P]) *model.Builder[P] {
		return q.WhereIn(c.Key, visible).
			Where(r.config.Tables.ModelPermissions+"."+c.Guard, "=", u.subject.Guard).
			Where(r.config.Tables.ModelPermissions+"."+c.Team, "=", r.team(ctx))
	}
}
