// Package billing demonstrates a third-party extension module.
package billing

import (
	"context"

	"go.feluqa.numerimondes.com/sdk"
	laravel "go.laravel.com"
	"go.laravel.com/console"
)

type extension struct{}

// New returns the module-root extension required by Feluqa's static generator.
func New() sdk.Extension { return extension{} }

func (extension) ID() string { return "billing" }

func (extension) Register(app *laravel.Registrar) error {
	app.Commands(statusCommand{})
	return nil
}

type statusCommand struct{}

func (statusCommand) Name() string        { return "billing:status" }
func (statusCommand) Description() string { return "Check that the billing extension is registered." }
func (statusCommand) Run(_ context.Context, output *console.Console) error {
	output.Success("Billing extension is registered.")
	return nil
}
