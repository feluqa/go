# Console

Feluqa's public import path for the Laravel Go console API. The package
forwards Laravel console types and helpers without introducing an adapter or
changing their type identity.

```go
import (
    "context"
    "feluqa.com/console"
)

type Greet struct{}

func (Greet) Name() string        { return "greet" }
func (Greet) Description() string { return "Greet the user." }
func (Greet) Run(ctx context.Context, c *console.Console) error {
    c.Success("Hello from Feluqa.")
    return nil
}
```

Register the command with Laravel Go as a `laravel.Command`. The `*console.Console`
argument is the same type used by Laravel Go, so the command can use its
standard flags, output, prompts, progress displays, and exit errors directly.
