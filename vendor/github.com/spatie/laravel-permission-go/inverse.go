package permission

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// AssignedToRole and AssignedToPermission load direct subject identities in the
// active team. Applications can query their own typed models with these IDs.
func (r *Registrar[R, P]) AssignedToRole(ctx context.Context, ref Ref, guard, modelType string) ([]Subject, error) {
	role, err := r.FindRole(ctx, ref, guard)
	if err != nil {
		return nil, err
	}
	return r.assigned(ctx, r.config.Tables.ModelRoles, r.config.Columns.RoleID, role.GrantID(), role.GrantGuard(), modelType)
}
func (r *Registrar[R, P]) AssignedToPermission(ctx context.Context, ref Ref, guard, modelType string) ([]Subject, error) {
	p, err := r.FindPermission(ctx, ref, guard)
	if err != nil {
		return nil, err
	}
	return r.assigned(ctx, r.config.Tables.ModelPermissions, r.config.Columns.PermissionID, p.GrantID(), p.GrantGuard(), modelType)
}
func (r *Registrar[R, P]) assigned(ctx context.Context, table, key string, id any, guard, modelType string) ([]Subject, error) {
	ids, err := r.modelAssignments(ctx, table, modelType, guard).Where(key, "=", id).OrderBy(r.config.Columns.ModelID).Pluck[string](ctx, r.config.Columns.ModelID)
	if err != nil {
		return nil, err
	}
	all := []Subject{}
	for _, id := range ids {
		all = append(all, Subject{Type: modelType, ID: id, Guard: guard})
	}
	return all, nil
}

func (r *Registrar[R, P]) AssignRoleToModels(ctx context.Context, ref Ref, guard, modelType string, ids ...string) error {
	return r.changeModels(ctx, true, ref, guard, modelType, attach, ids)
}
func (r *Registrar[R, P]) RemoveRoleFromModels(ctx context.Context, ref Ref, guard, modelType string, ids ...string) error {
	return r.changeModels(ctx, true, ref, guard, modelType, detach, ids)
}
func (r *Registrar[R, P]) SyncRoleModels(ctx context.Context, ref Ref, guard, modelType string, ids ...string) error {
	return r.changeModels(ctx, true, ref, guard, modelType, sync, ids)
}
func (r *Registrar[R, P]) AssignPermissionToModels(ctx context.Context, ref Ref, guard, modelType string, ids ...string) error {
	return r.changeModels(ctx, false, ref, guard, modelType, attach, ids)
}
func (r *Registrar[R, P]) RemovePermissionFromModels(ctx context.Context, ref Ref, guard, modelType string, ids ...string) error {
	return r.changeModels(ctx, false, ref, guard, modelType, detach, ids)
}
func (r *Registrar[R, P]) SyncPermissionModels(ctx context.Context, ref Ref, guard, modelType string, ids ...string) error {
	return r.changeModels(ctx, false, ref, guard, modelType, sync, ids)
}

func (r *Registrar[R, P]) changeModels(ctx context.Context, role bool, ref Ref, guard, modelType string, how change, ids []string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		guard = r.guard(guard)
		var existing []Subject
		var err error
		if role {
			existing, err = r.AssignedToRole(ctx, ref, guard, modelType)
		} else {
			existing, err = r.AssignedToPermission(ctx, ref, guard, modelType)
		}
		if err != nil {
			return err
		}
		wanted := map[string]bool{}
		for _, id := range ids {
			wanted[id] = true
		}
		changeOne := func(id string, remove bool) error {
			u, err := r.User(Subject{Type: modelType, ID: id, Guard: guard})
			if err != nil {
				return fmt.Errorf("subject %q: %w", id, err)
			}
			if role {
				if remove {
					return u.RemoveRole(ctx, ref)
				}
				return u.AssignRole(ctx, ref)
			}
			if remove {
				return u.RevokePermissionTo(ctx, ref)
			}
			return u.GivePermissionTo(ctx, ref)
		}
		if how == sync {
			for _, s := range existing {
				if !wanted[s.ID] {
					if err := changeOne(s.ID, true); err != nil {
						return err
					}
				}
			}
		}
		for _, id := range ids {
			if err := changeOne(id, how == detach); err != nil {
				return err
			}
		}
		return nil
	})
}
