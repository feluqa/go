package permission

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/db"
)

func (u *User[R, P]) Roles(ctx context.Context) ([]R, error) {
	r, c := u.registrar, u.registrar.config.Columns
	ids := u.assignments(ctx, r.config.Tables.ModelRoles).Select(c.RoleID)
	return r.models.Roles().Where(c.Guard, "=", u.subject.Guard).WhereIn(c.Team, []string{"", r.team(ctx)}).WhereIn(c.Key, ids).OrderBy(c.Key).Get(ctx)
}
func (u *User[R, P]) DirectPermissions(ctx context.Context) ([]P, error) {
	r, c := u.registrar, u.registrar.config.Columns
	ids := u.assignments(ctx, r.config.Tables.ModelPermissions).Select(c.PermissionID)
	return r.models.Permissions().Where(c.Guard, "=", u.subject.Guard).WhereIn(c.Key, ids).OrderBy(c.Key).Get(ctx)
}
func (u *User[R, P]) PermissionsViaRoles(ctx context.Context) ([]P, error) {
	roles, err := u.Roles(ctx)
	if err != nil {
		return nil, err
	}
	ids := []any{}
	for _, role := range roles {
		ids = append(ids, role.GrantID())
	}
	r, c := u.registrar, u.registrar.config.Columns
	permissions := db.Table(r.config.Tables.RolePermissions).WhereIn(c.RoleID, ids).Select(c.PermissionID)
	return r.models.Permissions().Where(c.Guard, "=", u.subject.Guard).WhereIn(c.Key, permissions).OrderBy(c.Key).Get(ctx)
}
func (u *User[R, P]) AllPermissions(ctx context.Context) ([]P, error) {
	direct, err := u.DirectPermissions(ctx)
	if err != nil {
		return nil, err
	}
	inherited, err := u.PermissionsViaRoles(ctx)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	all := []P{}
	for _, p := range append(direct, inherited...) {
		key := fmt.Sprint(p.GrantID())
		if !seen[key] {
			seen[key] = true
			all = append(all, p)
		}
	}
	return all, nil
}
func (u *User[R, P]) HasRole(ctx context.Context, ref Ref) (bool, error) {
	r := u.registrar
	role, err := r.FindRole(ctx, ref, u.subject.Guard)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return u.assignments(ctx, r.config.Tables.ModelRoles).Where(r.config.Columns.RoleID, "=", role.GrantID()).Exists(ctx)
}
func (u *User[R, P]) HasAnyRole(ctx context.Context, refs ...Ref) (bool, error) {
	for _, ref := range refs {
		ok, err := u.HasRole(ctx, ref)
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}
func (u *User[R, P]) HasAllRoles(ctx context.Context, refs ...Ref) (bool, error) {
	for _, ref := range refs {
		ok, err := u.HasRole(ctx, ref)
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}
func (u *User[R, P]) HasExactRoles(ctx context.Context, refs ...Ref) (bool, error) {
	ok, err := u.HasAllRoles(ctx, refs...)
	if err != nil || !ok {
		return false, err
	}
	ids := []string{}
	for _, ref := range refs {
		role, err := u.registrar.FindRole(ctx, ref, u.subject.Guard)
		if err != nil {
			return false, err
		}
		id := fmt.Sprint(role.GrantID())
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	roles, err := u.Roles(ctx)
	return len(roles) == len(ids), err
}

// HasPermissionTo reports unknown exact permissions as ErrNotFound. Wildcard
// checks may target names not stored as rows, matching PHP's implementation.
func (u *User[R, P]) HasPermissionTo(ctx context.Context, ref Ref) (bool, error) {
	all, err := u.AllPermissions(ctx)
	if err != nil {
		return false, err
	}
	return u.registrar.check(ctx, all, ref, u.subject.Guard)
}
func (r *Registrar[R, P]) check(ctx context.Context, all []P, ref Ref, guard string) (bool, error) {
	if ref.guard != "" && ref.guard != guard {
		return false, ErrGuardMismatch
	}
	if r.config.Wildcard && ref.id == nil {
		if err := r.config.Matcher.Validate(ref.name); err != nil {
			return false, err
		}
		for _, p := range all {
			ok, err := r.config.Matcher.Implies(p.GrantName(), ref.name)
			if err != nil || ok {
				return ok, err
			}
		}
		return false, nil
	}
	p, err := r.FindPermission(ctx, ref, guard)
	if err != nil {
		return false, err
	}
	if r.config.Wildcard {
		return r.check(ctx, all, Name(p.GrantName()), guard)
	}
	for _, grant := range all {
		if fmt.Sprint(grant.GrantID()) == fmt.Sprint(p.GrantID()) {
			return true, nil
		}
	}
	return false, nil
}

// CheckPermissionTo denies unknown permissions without swallowing I/O errors.
func (u *User[R, P]) CheckPermissionTo(ctx context.Context, ref Ref) (bool, error) {
	ok, err := u.HasPermissionTo(ctx, ref)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return ok, err
}
func (u *User[R, P]) HasDirectPermission(ctx context.Context, ref Ref) (bool, error) {
	p, err := u.registrar.FindPermission(ctx, ref, u.subject.Guard)
	if err != nil {
		return false, err
	}
	return u.assignments(ctx, u.registrar.config.Tables.ModelPermissions).Where(u.registrar.config.Columns.PermissionID, "=", p.GrantID()).Exists(ctx)
}
func (u *User[R, P]) HasAnyDirectPermission(ctx context.Context, refs ...Ref) (bool, error) {
	for _, ref := range refs {
		ok, err := u.HasDirectPermission(ctx, ref)
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}
func (u *User[R, P]) HasAllDirectPermissions(ctx context.Context, refs ...Ref) (bool, error) {
	for _, ref := range refs {
		ok, err := u.HasDirectPermission(ctx, ref)
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}
func (u *User[R, P]) HasAnyPermission(ctx context.Context, refs ...Ref) (bool, error) {
	for _, ref := range refs {
		ok, err := u.CheckPermissionTo(ctx, ref)
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}
func (u *User[R, P]) HasAllPermissions(ctx context.Context, refs ...Ref) (bool, error) {
	for _, ref := range refs {
		ok, err := u.CheckPermissionTo(ctx, ref)
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}
func (r *Registrar[R, P]) RolePermissions(ctx context.Context, ref Ref, guard string) ([]P, error) {
	role, err := r.FindRole(ctx, ref, guard)
	if err != nil {
		return nil, err
	}
	c := r.config.Columns
	ids := db.Table(r.config.Tables.RolePermissions).Where(c.RoleID, "=", role.GrantID()).Select(c.PermissionID)
	return r.models.Permissions().Where(c.Guard, "=", role.GrantGuard()).WhereIn(c.Key, ids).OrderBy(c.Key).Get(ctx)
}
func (r *Registrar[R, P]) RoleHasPermission(ctx context.Context, role Ref, guard string, ref Ref) (bool, error) {
	all, err := r.RolePermissions(ctx, role, guard)
	if err != nil {
		return false, err
	}
	return r.check(ctx, all, ref, r.guard(guard))
}

func (u *User[R, P]) RoleNames(ctx context.Context) ([]string, error) {
	roles, err := u.Roles(ctx)
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, r := range roles {
		names = append(names, r.GrantName())
	}
	return names, nil
}
func (u *User[R, P]) PermissionNames(ctx context.Context) ([]string, error) {
	permissions, err := u.AllPermissions(ctx)
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, p := range permissions {
		names = append(names, p.GrantName())
	}
	return names, nil
}
