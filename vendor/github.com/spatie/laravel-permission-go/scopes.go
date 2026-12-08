package permission

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// ScopeRole filters a native model query by any of the named roles. modelType is
// the stored morph alias, modelKey the qualified native key column. Negative
// scopes use NOT IN, preserving models without any assignment.
func (r *Registrar[R, P]) ScopeRole[T any](ctx context.Context, q *model.Builder[T], modelType, modelKey, guard string, without bool, refs ...Ref) (*model.Builder[T], error) {
	guard = r.guard(guard)
	c := r.config.Columns
	ids := []any{}
	for _, ref := range refs {
		role, err := r.FindRole(ctx, ref, guard)
		if err != nil {
			return nil, err
		}
		ids = append(ids, role.GrantID())
	}
	models, err := r.modelAssignments(ctx, r.config.Tables.ModelRoles, modelType, guard).WhereIn(c.RoleID, ids).Pluck[string](ctx, c.ModelID)
	if err != nil {
		return nil, err
	}
	if without {
		return q.WhereNotIn(modelKey, models), nil
	}
	return q.WhereIn(modelKey, models), nil
}

// ScopePermission checks stored exact grants, directly or through visible roles.
// Like PHP's query scopes, it does not expand wildcard patterns or super-admins.
func (r *Registrar[R, P]) ScopePermission[T any](ctx context.Context, q *model.Builder[T], modelType, modelKey, guard string, without bool, refs ...Ref) (*model.Builder[T], error) {
	guard = r.guard(guard)
	c := r.config.Columns
	ids := []any{}
	for _, ref := range refs {
		p, err := r.FindPermission(ctx, ref, guard)
		if err != nil {
			return nil, err
		}
		ids = append(ids, p.GrantID())
	}
	direct := r.modelAssignments(ctx, r.config.Tables.ModelPermissions, modelType, guard).WhereIn(c.PermissionID, ids).Select(c.ModelID)
	roleIDs := db.Table(r.config.Tables.RolePermissions).WhereIn(c.PermissionID, ids).Select(c.RoleID)
	visible := r.models.Roles().Where(c.Guard, "=", guard).WhereIn(c.Team, []string{"", r.team(ctx)}).WhereIn(c.Key, roleIDs).Select(c.Key)
	inherited := r.modelAssignments(ctx, r.config.Tables.ModelRoles, modelType, guard).WhereIn(c.RoleID, visible).Select(c.ModelID)
	models, err := direct.Union(inherited).Pluck[string](ctx, c.ModelID)
	if err != nil {
		return nil, err
	}
	if without {
		return q.WhereNotIn(modelKey, models), nil
	}
	return q.WhereIn(modelKey, models), nil
}
func (r *Registrar[R, P]) modelAssignments(ctx context.Context, table, modelType, guard string) *db.Query {
	c := r.config.Columns
	return db.Table(table).Where("model_type", "=", modelType).Where(c.Guard, "=", guard).Where(c.Team, "=", r.team(ctx))
}

// TeamIDs returns the user's role-assignment teams without changing active scope.
func (u *User[R, P]) TeamIDs(ctx context.Context) ([]string, error) {
	r, c := u.registrar, u.registrar.config.Columns
	if !r.config.Teams {
		return []string{}, nil
	}
	roles := r.models.Roles().Where(c.Guard, "=", u.subject.Guard).Select(c.Key)
	return db.Table(r.config.Tables.ModelRoles).Where("model_type", "=", u.subject.Type).Where(c.ModelID, "=", u.subject.ID).
		Where(c.Guard, "=", u.subject.Guard).Where(c.Team, "!=", "").WhereIn(c.RoleID, roles).Distinct().OrderBy(c.Team).Pluck[string](ctx, c.Team)
}

func (r *Registrar[R, P]) ScopeTeam[T any](ctx context.Context, q *model.Builder[T], modelType, modelKey, guard string, without bool, teams ...string) (*model.Builder[T], error) {
	c := r.config.Columns
	roles := r.models.Roles().Where(c.Guard, "=", r.guard(guard)).Select(c.Key)
	models := db.Table(r.config.Tables.ModelRoles).Where("model_type", "=", modelType).Where(c.Guard, "=", r.guard(guard)).
		WhereIn(c.Team, teams).WhereIn(c.RoleID, roles).Select(c.ModelID)
	if !r.config.Teams {
		models = models.WhereIn(c.RoleID, []any{})
	}
	ids, err := models.Pluck[string](ctx, c.ModelID)
	if err != nil {
		return nil, err
	}
	if without {
		return q.WhereNotIn(modelKey, ids), nil
	}
	return q.WhereIn(modelKey, ids), nil
}
