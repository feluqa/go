package forms

import (
	"context"

	"go.laravel.com/validation"
)

// StructRules runs the Rules() validation.Rules method of a typed form's input
// (go.laravel.com/validation) after the input decoded into target, a pointer to
// that struct. It runs beside the fields' own rule strings: a rule written with
// validation.For is checked by the compiler, and its failures come back keyed by
// the same paths ("sections.0.heading") as the fields' own. A target without a
// Rules method passes. data is the validated input, for presence rules.
func StructRules(ctx context.Context, target any, data map[string]any) (ValidationErrors, error) {
	if _, ok := target.(interface{ Rules() validation.Rules }); !ok {
		return nil, nil
	}
	failed, err := validation.Validator{}.Validate(ctx, validation.Input{Target: target, Data: data})
	if err != nil || len(failed) == 0 {
		return nil, err
	}
	out := ValidationErrors{}
	for _, field := range failed {
		out[field.Field] = append(out[field.Field], field.Messages...)
	}

	return out, nil
}
