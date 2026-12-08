package permission

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/event"
)

type RoleAttached struct {
	Subject Subject
	Team    string
	IDs     []string
}
type RoleDetached struct {
	Subject Subject
	Team    string
	IDs     []string
}

// Permission events have RoleID set for role grants, or Subject for direct grants.
type PermissionAttached struct {
	Subject Subject
	RoleID  string
	Team    string
	IDs     []string
}
type PermissionDetached struct {
	Subject Subject
	RoleID  string
	Team    string
	IDs     []string
}

type change int

const (
	attach change = iota
	detach
	sync
)

func (u *User[R, P]) assignments(ctx context.Context, table string) *db.Query {
	c := u.registrar.config.Columns
	return db.Table(table).Where("model_type", "=", u.subject.Type).Where(c.ModelID, "=", u.subject.ID).
		Where(c.Guard, "=", u.subject.Guard).Where(c.Team, "=", u.registrar.team(ctx))
}
func (u *User[R, P]) values(ctx context.Context) db.Values {
	c := u.registrar.config.Columns
	return db.Values{"model_type": u.subject.Type, c.ModelID: u.subject.ID, c.Guard: u.subject.Guard, c.Team: u.registrar.team(ctx)}
}
func (u *User[R, P]) AssignRole(ctx context.Context, refs ...Ref) error {
	return u.changeRoles(ctx, attach, refs)
}
func (u *User[R, P]) RemoveRole(ctx context.Context, refs ...Ref) error {
	return u.changeRoles(ctx, detach, refs)
}
func (u *User[R, P]) SyncRoles(ctx context.Context, refs ...Ref) error {
	return u.changeRoles(ctx, sync, refs)
}
func (u *User[R, P]) GivePermissionTo(ctx context.Context, refs ...Ref) error {
	return u.changePermissions(ctx, attach, refs)
}
func (u *User[R, P]) RevokePermissionTo(ctx context.Context, refs ...Ref) error {
	return u.changePermissions(ctx, detach, refs)
}
func (u *User[R, P]) SyncPermissions(ctx context.Context, refs ...Ref) error {
	return u.changePermissions(ctx, sync, refs)
}

func (u *User[R, P]) changeRoles(ctx context.Context, how change, refs []Ref) error {
	r := u.registrar
	return db.Transaction(ctx, func(ctx context.Context) error {
		ids := []any{}
		for _, ref := range refs {
			role, err := r.FindRole(ctx, ref, u.subject.Guard)
			if err != nil {
				return err
			}
			ids = append(ids, role.GrantID())
		}
		added, removed, err := changePivot(ctx, u.assignments(ctx, r.config.Tables.ModelRoles), u.values(ctx), r.config.Columns.RoleID, ids, how)
		if err != nil || !r.config.Events {
			return err
		}
		if len(removed) > 0 {
			if err = event.Dispatch(ctx, RoleDetached{u.subject, r.team(ctx), removed}); err != nil {
				return err
			}
		}
		if len(added) > 0 {
			return event.Dispatch(ctx, RoleAttached{u.subject, r.team(ctx), added})
		}
		return nil
	})
}
func (u *User[R, P]) changePermissions(ctx context.Context, how change, refs []Ref) error {
	r := u.registrar
	return db.Transaction(ctx, func(ctx context.Context) error {
		ids := []any{}
		for _, ref := range refs {
			p, err := r.FindPermission(ctx, ref, u.subject.Guard)
			if err != nil {
				return err
			}
			ids = append(ids, p.GrantID())
		}
		added, removed, err := changePivot(ctx, u.assignments(ctx, r.config.Tables.ModelPermissions), u.values(ctx), r.config.Columns.PermissionID, ids, how)
		if err != nil || !r.config.Events {
			return err
		}
		if len(removed) > 0 {
			if err = event.Dispatch(ctx, PermissionDetached{Subject: u.subject, Team: r.team(ctx), IDs: removed}); err != nil {
				return err
			}
		}
		if len(added) > 0 {
			return event.Dispatch(ctx, PermissionAttached{Subject: u.subject, Team: r.team(ctx), IDs: added})
		}
		return nil
	})
}

func changePivot(ctx context.Context, q *db.Query, values db.Values, key string, ids []any, how change) (added, removed []string, err error) {
	previous, err := q.Pluck[string](ctx, key)
	if err != nil {
		return nil, nil, err
	}
	if how == detach || how == sync {
		remove := q
		if how == detach {
			remove = remove.WhereIn(key, ids)
		} else {
			remove = remove.WhereNotIn(key, ids)
		}
		removed, err = remove.Pluck[string](ctx, key)
		if err != nil {
			return nil, nil, err
		}
		if _, err = remove.Delete(ctx); err != nil {
			return nil, nil, err
		}
	}
	if how != detach {
		for _, id := range ids {
			text := fmt.Sprint(id)
			if slices.Contains(previous, text) || slices.Contains(added, text) {
				continue
			}
			row := db.Values{}
			for k, v := range values {
				row[k] = v
			}
			row[key] = id
			count, e := q.InsertOrIgnore(ctx, row)
			if e != nil {
				return nil, nil, e
			}
			if count > 0 {
				added = append(added, text)
			}
		}
	}
	return added, removed, nil
}

func (r *Registrar[R, P]) GivePermissionToRole(ctx context.Context, role Ref, guard string, refs ...Ref) error {
	return r.changeRolePermissions(ctx, role, guard, attach, refs)
}
func (r *Registrar[R, P]) RevokePermissionFromRole(ctx context.Context, role Ref, guard string, refs ...Ref) error {
	return r.changeRolePermissions(ctx, role, guard, detach, refs)
}
func (r *Registrar[R, P]) SyncRolePermissions(ctx context.Context, role Ref, guard string, refs ...Ref) error {
	return r.changeRolePermissions(ctx, role, guard, sync, refs)
}
func (r *Registrar[R, P]) changeRolePermissions(ctx context.Context, ref Ref, guard string, how change, refs []Ref) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		role, err := r.FindRole(ctx, ref, guard)
		if err != nil {
			return err
		}
		ids := []any{}
		for _, ref := range refs {
			p, err := r.FindPermission(ctx, ref, role.GrantGuard())
			if err != nil {
				return err
			}
			ids = append(ids, p.GrantID())
		}
		c := r.config.Columns
		q := db.Table(r.config.Tables.RolePermissions).Where(c.RoleID, "=", role.GrantID())
		added, removed, err := changePivot(ctx, q, db.Values{c.RoleID: role.GrantID()}, c.PermissionID, ids, how)
		if err != nil || !r.config.Events {
			return err
		}
		if len(removed) > 0 {
			if err = event.Dispatch(ctx, PermissionDetached{RoleID: fmt.Sprint(role.GrantID()), Team: role.GrantTeam(), IDs: removed}); err != nil {
				return err
			}
		}
		if len(added) > 0 {
			return event.Dispatch(ctx, PermissionAttached{RoleID: fmt.Sprint(role.GrantID()), Team: role.GrantTeam(), IDs: added})
		}
		return nil
	})
}

func (r *Registrar[R, P]) DeleteRole(ctx context.Context, ref Ref, guard string) error {
	role, err := r.FindRole(ctx, ref, guard)
	if err != nil {
		return err
	}
	_, err = r.models.Roles().Where(r.config.Columns.Key, "=", role.GrantID()).Delete(ctx)
	return err
}
func (r *Registrar[R, P]) DeletePermission(ctx context.Context, ref Ref, guard string) error {
	p, err := r.FindPermission(ctx, ref, guard)
	if err != nil {
		return err
	}
	_, err = r.models.Permissions().Where(r.config.Columns.Key, "=", p.GrantID()).Delete(ctx)
	return err
}
