# Configuration

The `config` package combines named configuration sources into a dotted-key tree. Source names define the path prefix, and nested maps from separate sources merge recursively.

## Build a configuration tree

```go
package main

import (
	"fmt"

	"go.feluqa.numerimondes.com/config"
)

func main() {
	settings, err := config.Build(
		config.Source{
			Name: "app",
			Values: config.Config{
				"name":        "Ledger",
				"environment": "production",
			},
		},
		config.Source{
			Name: "database",
			Values: config.Config{
				"driver": "sqlite",
				"dsn":    "storage/app.sqlite",
			},
		},
		config.Source{
			Name: "database.pool",
			Values: config.Config{
				"max_open": 10,
			},
		},
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(settings.String("app.name"))
	fmt.Println(settings.String("database.driver"))
	fmt.Println(settings.MustGet("database.pool.max_open"))
}
```

The resulting keys are `app.name`, `app.environment`, `database.driver`, `database.dsn`, and `database.pool.max_open`.

## Read values

- `Get(key)` returns the value and whether the full dotted key exists.
- `String(key)` returns a string value, or an empty string when the key is missing or has another type.
- `Strings(key)` returns a copy of a `[]string` value.
- `MustGet(key)` returns the value or panics when the key is missing.
- `Clone()` returns a detached copy of the configuration tree.

`Build` returns an error when source names are empty or invalid, or when sources define the same leaf key. Add a source under a new dotted prefix to extend the tree without replacing an existing value.
