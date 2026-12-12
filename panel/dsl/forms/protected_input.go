package forms

import "feluqa.com/panel/request"

// ApplyProtectedInput replaces protected values using the server's resolver,
// without letting a browser value control the resolution.
func ApplyProtectedInput(ctx *request.Ctx, children []any, input map[string]any) error {
	for _, field := range SubmittedFields(children) {
		core := field.CoreState()
		name := field.FieldName()
		if core.lockedFn != nil {
			value, err := core.lockedFn(ctx)
			if err != nil {
				return err
			}
			input[name] = value
			continue
		}
		rows, _ := input[name].([]any)
		for _, item := range rows {
			row, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if err := ApplyProtectedInput(ctx, core.ChildFields(), row); err != nil {
				return err
			}
		}
	}
	return nil
}
