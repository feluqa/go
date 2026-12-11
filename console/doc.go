// Package console provides Feluqa's public path for the Laravel Go console
// API. Its types are aliases of go.laravel.com/console, so they work directly
// with Laravel Go commands and preserve type identity.
//
// Commands should implement go.laravel.com.Command and accept
// *console.Console in Run. Use Console methods for output, prompts, progress,
// and exit status handling.
package console
