// Package console exposes Laravel Go's console API through Feluqa's public
// import path. Its aliases preserve type identity, so Feluqa commands can
// implement go.laravel.com.Command directly without adapters.
package console

import (
	laravelconsole "go.laravel.com/console"
)

// Console is Laravel Go's command input and output context.
type Console = laravelconsole.Console

// Verbosity controls console output detail.
type Verbosity = laravelconsole.Verbosity

// Tone is a semantic console color role.
type Tone = laravelconsole.Tone

// ExitError and UsageError are Laravel Go's command error types.
type ExitError = laravelconsole.ExitError
type UsageError = laravelconsole.UsageError

// Progress and ProgressGroup are Laravel Go's progress display types.
type Progress = laravelconsole.Progress
type ProgressGroup = laravelconsole.ProgressGroup

// Option configures a Laravel Go console prompt.
type Option = laravelconsole.Option

// Item is a selectable console prompt item.
type Item[T comparable] = laravelconsole.Item[T]

const (
	Quiet       = laravelconsole.Quiet
	Normal      = laravelconsole.Normal
	Verbose     = laravelconsole.Verbose
	VeryVerbose = laravelconsole.VeryVerbose
	Debug       = laravelconsole.Debug

	Info    = laravelconsole.Info
	Success = laravelconsole.Success
	Warning = laravelconsole.Warning
	Error   = laravelconsole.Error
	Accent  = laravelconsole.Accent
	Muted   = laravelconsole.Muted
)

// New creates a Laravel Go console bound to the supplied input and output.
var New = laravelconsole.New

// Exit returns a Laravel Go command exit status.
var Exit = laravelconsole.Exit

// Usagef returns a Laravel Go usage error.
var Usagef = laravelconsole.Usagef

// Escape escapes text for Laravel Go console markup.
var Escape = laravelconsole.Escape

// ShutdownSignals lists the signals supported by Laravel Go commands.
var ShutdownSignals = laravelconsole.ShutdownSignals

var (
	Default     = laravelconsole.Default
	Defaults    = laravelconsole.Defaults
	Required    = laravelconsole.Required
	Placeholder = laravelconsole.Placeholder
	Hint        = laravelconsole.Hint
	Searchable  = laravelconsole.Searchable
	Suggest     = laravelconsole.Suggest
	SuggestFunc = laravelconsole.SuggestFunc
	Multiline   = laravelconsole.Multiline
)

// Validate adds a validation callback to a prompt.
func Validate[T any](check func(answer T) error) Option {
	return laravelconsole.Validate(check)
}
