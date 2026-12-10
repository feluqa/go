package page

import (
	"context"
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
	formsview "go.feluqa.numerimondes.com/panel/dsl/forms"

	"go.feluqa.numerimondes.com/panel/request"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"maps"
	"slices"
)

// FormEdit is a form a page edit found by name.
type FormEdit struct{ *Spot }

// Form is the form named name.
func (v *View) Form(name string) *FormEdit { return &FormEdit{v.spot(kindForm, name)} }

func (f *FormEdit) form() (*formsview.FormBuilder, bool) {
	m, ok := f.find()
	if !ok {
		return nil, false
	}
	form, _ := m.Node.(*formsview.FormBuilder)

	return form, true
}

// Fill adds values to the form's record: the values of the fields a host
// added, read from its own tables. The package's own values win.
func (f *FormEdit) Fill(values map[string]any) {
	if form, ok := f.form(); ok {
		// A copy: the record may be a map the package keeps beyond the request.
		form.RecordValue = maps.Clone(form.RecordValue)
		if form.RecordValue == nil {
			form.RecordValue = map[string]any{}
		}
		for key, value := range values {
			if _, taken := form.RecordValue[key]; !taken {
				form.RecordValue[key] = value
			}
		}
	}
}

// SubmitHook runs beside a form's own submit with the validated input, the
// host's fields included. An error stops the submit: Invalid(errs) answers 422.
type SubmitHook func(ctx *actionview.ActionCtx, in map[string]any) error

// BeforeSubmit runs hook before the form's own submit handler.
func (f *FormEdit) BeforeSubmit(hook SubmitHook) { f.wrapSubmit(hook, nil) }

// AfterSubmit runs hook after the form's own submit handler succeeded, e.g. to
// save the host's fields in its own table. With a database, the handler and
// the hooks share one transaction: a failing hook rolls the form's save back.
func (f *FormEdit) AfterSubmit(hook SubmitHook) { f.wrapSubmit(nil, hook) }

func (f *FormEdit) wrapSubmit(before, after SubmitHook) {
	form, ok := f.form()
	if !ok {
		return
	}
	if form.Submit == nil {
		f.v.fail("form %q has no OnSubmit to hook into", form.Name())

		return
	}
	submit := form.Submit
	form.Submit = func(actx *actionview.ActionCtx) (actionspkg.Outcome, error) {
		return inTransaction(actx, func(actx *actionview.ActionCtx) (actionspkg.Outcome, error) {
			if before != nil {
				if err := before(actx, maps.Clone(actx.Form)); err != nil {
					return nil, err
				}
			}
			out, err := submit(actx)
			if err != nil || after == nil {
				return out, err
			}

			return out, after(actx, maps.Clone(actx.Form))
		})
	}
}

// inTransaction runs fn in a database transaction with actx bound to it. An
// application with no database URL runs fn without one; with a database, a
// transaction that cannot begin fails the submit, so fn never runs outside the
// transaction it was promised.
func inTransaction(actx *actionview.ActionCtx, fn func(*actionview.ActionCtx) (actionspkg.Outcome, error)) (actionspkg.Outcome, error) {
	if !hasApplication(actx) {
		return fn(actx)
	}
	var out actionspkg.Outcome
	ran := false
	err := db.Transaction(actx, func(tx context.Context) error {
		ran = true
		ctx := *actx.Ctx
		ctx.Context = tx
		bound := *actx
		bound.Ctx = &ctx
		var err error
		out, err = fn(&bound)

		return err
	})
	if !ran && config.From(actx).Database.URL == "" {
		return fn(actx)
	}

	return out, err
}

// hasApplication reports a database handle on ctx: db.From panics without an
// application (a bare context in a unit test).
func hasApplication(ctx context.Context) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()

	return db.From(ctx) != nil
}

// formFieldNames are each form's top-level field names, to tell after the
// edits which fields a host added to a typed form.
func FormFieldNames(ctx *request.Ctx, root any) map[*formsview.FormBuilder][]string {
	out := map[*formsview.FormBuilder][]string{}
	for _, m := range editTree(ctx).FindAll(&rootList{v: &View{Root: root}}, func(n any) bool { _, ok := n.(*formsview.FormBuilder); return ok }) {
		form := m.Node.(*formsview.FormBuilder)
		for _, field := range formsview.TopLevelFields(form.Children) {
			out[form] = append(out[form], field.FieldName())
		}
	}

	return out
}

// markAddedFields records the fields the edits added to each form: a typed
// form's input type does not contain them, so validation and decoding omit them.
// A field the edits took out of a typed form fails: the package's handler
// would get its zero value and save it over the record's.
func MarkAddedFields(ctx *request.Ctx, before map[*formsview.FormBuilder][]string, root any) error {
	after := FormFieldNames(ctx, root)
	for form, names := range before {
		for _, name := range names {
			if !slices.Contains(after[form], name) && form.InputHolds(name) {
				return fmt.Errorf("field %q is part of form %q's input (%s): an edit cannot take it out, or the form saves its zero value; move or wrap it instead", name, form.Name(), form.InputType)
			}
		}
	}
	for form, names := range after {
		if _, existed := before[form]; !existed {
			continue
		}
		for _, name := range names {
			if !slices.Contains(before[form], name) && !slices.Contains(form.Added, name) {
				form.Added = append(form.Added, name)
			}
		}
	}

	return nil
}
