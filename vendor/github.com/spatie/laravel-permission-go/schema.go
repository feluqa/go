package permission

import (
	"context"

	"go.laravel.com/schema"
)

func createTables(ctx context.Context, c Config) error {
	t, n := c.Tables, c.Columns
	if err := schema.Create(ctx, t.Permissions, func(b *schema.Blueprint) {
		b.BigIncrements(n.Key)
		b.String(n.Name).Length(191)
		b.String(n.Guard).Length(64)
		b.Unique(n.Name, n.Guard)
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, t.Roles, func(b *schema.Blueprint) {
		b.BigIncrements(n.Key)
		b.String(n.Name).Length(191)
		b.String(n.Guard).Length(64)
		b.String(n.Team).Length(64).Default("")
		b.Unique(n.Name, n.Guard, n.Team)
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, t.RolePermissions, func(b *schema.Blueprint) {
		b.ForeignID(n.RoleID).References(t.Roles, n.Key).CascadeOnDelete()
		b.ForeignID(n.PermissionID).References(t.Permissions, n.Key).CascadeOnDelete()
		b.Primary(n.RoleID, n.PermissionID)
	}); err != nil {
		return err
	}
	for _, pivot := range []struct{ table, key, target string }{{t.ModelRoles, n.RoleID, t.Roles}, {t.ModelPermissions, n.PermissionID, t.Permissions}} {
		if err := schema.Create(ctx, pivot.table, func(b *schema.Blueprint) {
			b.ForeignID(pivot.key).References(pivot.target, n.Key).CascadeOnDelete()
			b.String("model_type").Length(100)
			b.String(n.ModelID).Length(191)
			b.String(n.Guard).Length(64)
			b.String(n.Team).Length(64).Default("")
			b.Primary(pivot.key, "model_type", n.ModelID, n.Guard, n.Team)
			b.Index("model_type", n.ModelID, n.Guard, n.Team)
		}); err != nil {
			return err
		}
	}
	return nil
}
