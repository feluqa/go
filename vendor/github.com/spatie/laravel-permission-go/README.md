# Associate users with roles and permissions in Laravel Go applications

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-permission-go?style=flat-square)](https://github.com/spatie/laravel-permission-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-permission-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-permission-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-permission-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-permission-go)

This package allows you to manage user permissions and roles in a database.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-permission-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-permission-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.2.0` or newer.

```sh
go get github.com/spatie/laravel-permission-go@v0.1.3
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
	"github.com/spatie/laravel-permission-go"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{permission.New()},
	}
}
```

Run `go run . migrate` in your application to create the package tables. `go get` alone does not activate the package.

## Usage

```go
func assignWriter(ctx context.Context, user *User) error {
	return permission.AssignRole(ctx, user, permission.Name("writer"))
}

func canEdit(ctx context.Context, user *User) (bool, error) {
	return permission.Can(ctx, user, permission.Name("edit articles"))
}
```

Import `context` alongside the package. `User` is your saved application model. [Create the role and its permissions](docs/basic-usage/basic-usage.md) before assigning it.

`HasRole`, `HasPermissionTo` and `CheckPermissionTo` also accept the saved model directly. Use `Can` for authorization, including a [super-admin rule](docs/basic-usage/super-admin.md). Use `HasPermissionTo` to inspect stored grants without that override.

Every guard has its own permissions and roles. See [multiple guards](docs/basic-usage/multiple-guards.md), [teams](docs/basic-usage/teams-permissions.md) and [middleware](docs/basic-usage/middleware.md).

See the [documentation](https://spatie.be/docs/laravel-permission-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-permission-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
