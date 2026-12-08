# Changelog

## v0.1.3

- Require Laravel Go v0.2.0 and return context-aware authorization abilities.
- Remove the context argument from `Registrar.Ability`. Checks now use the context passed to `auth.AuthorizeFor` or the ability itself, including its team and cancellation.

## v0.1.2

- Add model-first `AssignRole`, `HasRole`, `HasPermissionTo`, `CheckPermissionTo` and `Can` shortcuts.
- Preserve guard selection, request-local teams and the distinction between stored grants and authorization hooks.

## v0.1.1

- Bind permission operations to saved native models with `For`, using primary keys, morph aliases and optional model guards.
- Add native relationship scopes that retain guard, team and custom model visibility constraints.
- Document native role and direct permission fields without removing explicit subject APIs.

## v0.1.0

- Initial Go port of Spatie Laravel Permission using Laravel Go v0.1.0.
- Persistent roles, direct and inherited permissions, guards, team scopes, wildcard checks and atomic assignment sync.
- Replaceable native ORM models, factories, query scopes, team resolvers, wildcard matchers and authorization hooks.
- HTTP middleware, typed policy abilities, inverse assignments, model query scopes, events and console commands.
- Documentation follows the PHP package's page hierarchy, with Go-specific differences documented explicitly.
