package forms

import (
	"context"
	"time"
)

// Context supplies request data needed by decoding and validation. It embeds
// context.Context so host rules can use request scoped services such as a DB.
type Context interface {
	context.Context
	FormContentLocales() []string
	FormValidationMessages() map[string]string
	FormLocation() *time.Location
}

func location(ctx Context) *time.Location {
	if ctx == nil || ctx.FormLocation() == nil {
		return time.UTC
	}
	return ctx.FormLocation()
}
