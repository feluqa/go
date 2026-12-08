package permission

import (
	"context"
	"flag"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
)

type createPermissionCommand[R RoleModel, P Grant] struct {
	registrar *Registrar[R, P]
	guard     string
}

func (*createPermissionCommand[R, P]) Name() string { return "permission:create-permission" }
func (*createPermissionCommand[R, P]) Description() string {
	return "Create a permission if it does not exist"
}
func (c *createPermissionCommand[R, P]) Flags(f *flag.FlagSet) {
	f.StringVar(&c.guard, "guard", "", "Authorization guard")
}
func (*createPermissionCommand[R, P]) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "name", Required: true}}
}
func (c *createPermissionCommand[R, P]) Run(ctx context.Context, out *console.Console) error {
	p, err := c.registrar.FindOrCreatePermission(ctx, out.Args[0], c.guard)
	if err != nil {
		return err
	}
	out.Line(p.GrantName())
	return nil
}

type createRoleCommand[R RoleModel, P Grant] struct {
	registrar                *Registrar[R, P]
	guard, team, permissions string
}

func (*createRoleCommand[R, P]) Name() string        { return "permission:create-role" }
func (*createRoleCommand[R, P]) Description() string { return "Create a role and assign permissions" }
func (c *createRoleCommand[R, P]) Flags(f *flag.FlagSet) {
	f.StringVar(&c.guard, "guard", "", "Authorization guard")
	f.StringVar(&c.team, "team-id", "", "Team ID")
	f.StringVar(&c.permissions, "permissions", "", "Pipe-separated permissions to create and assign")
}
func (*createRoleCommand[R, P]) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "name", Required: true}}
}
func (c *createRoleCommand[R, P]) Run(ctx context.Context, out *console.Console) error {
	if c.team != "" && !c.registrar.config.Teams {
		return ErrInvalid
	}
	ctx = WithTeam(ctx, c.team)
	return db.Transaction(ctx, func(ctx context.Context) error {
		role, err := c.registrar.FindOrCreateRole(ctx, out.Args[0], c.guard)
		if err != nil {
			return err
		}
		refs := []Ref{}
		if c.permissions != "" {
			for _, name := range strings.Split(c.permissions, "|") {
				p, err := c.registrar.FindOrCreatePermission(ctx, strings.TrimSpace(name), c.guard)
				if err != nil {
					return err
				}
				refs = append(refs, FromModel(p))
			}
		}
		if err := c.registrar.GivePermissionToRole(ctx, FromModel(role), c.guard, refs...); err != nil {
			return err
		}
		out.Line(role.GrantName())
		return nil
	})
}

type showCommand[R RoleModel, P Grant] struct {
	registrar   *Registrar[R, P]
	guard, team string
}

func (*showCommand[R, P]) Name() string { return "permission:show" }
func (*showCommand[R, P]) Description() string {
	return "Show roles and their permissions in a guard and team"
}
func (c *showCommand[R, P]) Flags(f *flag.FlagSet) {
	f.StringVar(&c.guard, "guard", "", "Authorization guard")
	f.StringVar(&c.team, "team-id", "", "Team ID")
}
func (c *showCommand[R, P]) Run(ctx context.Context, out *console.Console) error {
	r := c.registrar
	ctx = WithTeam(ctx, c.team)
	n := r.config.Columns
	roles, err := r.models.Roles().Where(n.Guard, "=", r.guard(c.guard)).WhereIn(n.Team, []string{"", r.team(ctx)}).OrderBy(n.Name).Get(ctx)
	if err != nil {
		return err
	}
	rows := [][]string{}
	for _, role := range roles {
		permissions, err := r.RolePermissions(ctx, FromModel(role), role.GrantGuard())
		if err != nil {
			return err
		}
		names := []string{}
		for _, p := range permissions {
			names = append(names, p.GrantName())
		}
		rows = append(rows, []string{role.GrantName(), role.GrantGuard(), role.GrantTeam(), strings.Join(names, ", ")})
	}
	out.Table([]string{"Role", "Guard", "Team", "Permissions"}, rows)
	return nil
}
