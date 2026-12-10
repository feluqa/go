package panel

import (
	"errors"
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	"go.feluqa.numerimondes.com/support"
	tablepkg "go.feluqa.numerimondes.com/tables"
)

// RecordFunc is the body of a record action: nil effects fall back to the action's default tail.
type RecordFunc func(ctx *ActionCtx) (*actionspkg.Effects, error)

func withTail(fn RecordFunc, tail func() *actionspkg.Effects) ActionHandler {
	return func(ctx *ActionCtx) (actionspkg.Outcome, error) {
		effects, err := fn(ctx)
		if err != nil {
			return nil, err
		}
		if effects != nil {
			return effects, nil
		}

		return tail(), nil
	}
}

// RecordAction is a single-row server action with a default "Done" notify and refresh.
func (s *PageBuilder) RecordAction(name string, using RecordFunc, tail ...func() *actionspkg.Effects) *ActionBuilder {
	return s.Action(name).Handle(withTail(using, s.tailOr(tail, "action.done")), actionspkg.NeedRow)
}

// BulkRecordAction is a bulk server action; an empty selection notifies and skips the closure.
func (s *PageBuilder) BulkRecordAction(name string, using RecordFunc, tail ...func() *actionspkg.Effects) *ActionBuilder {
	wrapped := withTail(using, s.tailOr(tail, "action.done"))

	return s.Action(name).Handle(func(ctx *ActionCtx) (actionspkg.Outcome, error) {
		if len(ctx.Selection) == 0 && !ctx.AllMatching {
			return actionspkg.NewEffects().Notify(ctx.Trans("table.nothing_selected"), "warning"), nil
		}

		return wrapped(ctx)
	}, actionspkg.NeedSelection)
}

func (s *PageBuilder) tailOr(tail []func() *actionspkg.Effects, key string) func() *actionspkg.Effects {
	if len(tail) > 0 && tail[0] != nil {
		return tail[0]
	}

	return func() *actionspkg.Effects { return actionspkg.NewEffects().Notify(s.trans(key)).RefreshTable() }
}

func (a *ActionBuilder) clientOnly() bool {
	if a.handler != nil || a.queryFn != nil || a.spec == nil {
		return false
	}
	kind, _ := a.spec["type"].(string)
	return kind == "visit" || kind == "submit"
}

// formWithActions appends the inner actions to a form as an actions row.
func (s *PageBuilder) formWithActions(form *FormBuilder, actions ...*ActionBuilder) *FormBuilder {
	form.children = append(form.children, s.ActionsRow(actions...))

	return form
}

// CreateOpts configures CreateAction.
type CreateOpts struct {
	Form          *FormBuilder
	Store         RecordFunc
	DefaultRecord map[string]any
	Name, Title   string
}

// CreateAction is create-in-modal: the form plus Create and Cancel.
func (s *PageBuilder) CreateAction(opts CreateOpts) *ActionBuilder {
	name := support.FirstOr([]string{opts.Name}, "create")
	record := opts.DefaultRecord
	if record == nil {
		record = map[string]any{}
	}
	opts.Form.Record(record)
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("entity.create.success")).CloseModal().RefreshTable()
	}
	store := s.Action(name+"Store").Label(s.trans("action.create")).Color("primary").
		Handle(withTail(opts.Store, tail), actionspkg.NeedForm)
	cancel := s.CloseButton(name+"Cancel", s.trans("action.cancel"))

	return s.Action(name).Label(s.trans("action.create")).
		Modal(support.FirstOr([]string{opts.Title}, s.trans("create.title")), s.formWithActions(opts.Form, store, cancel))
}

// EditOpts configures EditAction.
type EditOpts struct {
	Form                  *FormBuilder
	Load                  ModalQuery
	Save                  RecordFunc
	Name, Title, SaveName string
}

// EditAction is edit-in-modal, preloaded per row by Load.
func (s *PageBuilder) EditAction(opts EditOpts) *ActionBuilder {
	name := support.FirstOr([]string{opts.Name}, "edit")
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("entity.update.success")).CloseModal().RefreshTable()
	}
	save := s.Action(support.FirstOr([]string{opts.SaveName}, name+"Save")).Label(s.trans("action.save")).Color("primary").
		Handle(withTail(opts.Save, tail), actionspkg.NeedRow, actionspkg.NeedForm)
	cancel := s.CloseButton(name+"Cancel", s.trans("action.cancel"))

	return s.Action(name).Label(s.trans("action.edit")).
		Modal(support.FirstOr([]string{opts.Title}, s.trans("edit.title")), s.formWithActions(opts.Form, save, cancel)).
		Query(opts.Load, actionspkg.NeedRow)
}

// ViewOpts configures ViewAction.
type ViewOpts struct {
	Load        ModalQuery
	Body        Node
	Name, Title string
}

// ViewAction is a read-only detail modal; DisplayValue(nil).Field(...) nodes read the loaded data.
func (s *PageBuilder) ViewAction(opts ViewOpts) *ActionBuilder {
	name := support.FirstOr([]string{opts.Name}, "view")
	body := s.Stack(opts.Body, s.ActionsRow(s.CloseButton(name+"Close", "Close")))

	return s.Action(name).Label("View").Modal(support.FirstOr([]string{opts.Title}, "View record"), body).Query(opts.Load, actionspkg.NeedRow)
}

// DeleteAction is a confirmed, danger-styled delete of the clicked row.
func (s *PageBuilder) DeleteAction(using RecordFunc, name ...string) *ActionBuilder {
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("delete.notify.success")).RefreshTable()
	}

	return s.RecordAction(support.FirstOr(name, "delete"), using, tail).
		Label(s.trans("action.delete")).Color("danger").
		Confirm(s.trans("delete.confirm.title"), s.trans("delete.confirm.body"))
}

// BulkDeleteAction is a confirmed delete of the selection.
func (s *PageBuilder) BulkDeleteAction(using RecordFunc, name ...string) *ActionBuilder {
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("delete.notify.bulk_success")).RefreshTable()
	}

	return s.BulkRecordAction(support.FirstOr(name, "delete"), using, tail).
		Label(s.trans("action.delete_selected")).Color("danger").
		Confirm(s.trans("delete.confirm.bulk_title"), s.trans("delete.confirm.body"))
}

// ReplicateAction clones the clicked row; no auto-redirect.
func (s *PageBuilder) ReplicateAction(using RecordFunc, name ...string) *ActionBuilder {
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("replicate.notify.success")).RefreshTable()
	}

	return s.RecordAction(support.FirstOr(name, "replicate"), using, tail).Label(s.trans("action.replicate"))
}

// SaveAction is a form footer Save (mod+s) that submits the enclosing form.
func (s *PageBuilder) SaveAction(label ...string) *ActionBuilder {
	return s.Action("save").Label(support.FirstOr(label, "Save")).Color("primary").Keybinding("mod+s").Submit()
}

// SaveCancel is a Save/…/Cancel footer row.
func (s *PageBuilder) SaveCancel(cancelURL string, extra ...*ActionBuilder) *RawNode {
	actions := append([]*ActionBuilder{s.SaveAction()}, extra...)

	return s.ActionsRow(append(actions, s.Action("cancel").Label("Cancel").URL(cancelURL))...)
}

// ExportAction is a header or bulk action that downloads the table's rows as CSV or XLSX.
func (s *PageBuilder) ExportAction(opts actionspkg.ExportOpts) *ActionBuilder {
	formats := opts.Formats
	if formats == nil {
		formats = []string{actionspkg.ExportCSV, actionspkg.ExportXLSX}
	}
	if len(formats) == 0 {
		panic("panel: ExportAction needs at least one format")
	}
	maxRows := opts.MaxRows
	if maxRows == 0 {
		maxRows = 50000
	}
	if maxRows < 1 {
		panic("panel: ExportAction MaxRows must be at least 1")
	}
	params := map[string]any{"formats": formats, "maxRows": maxRows}
	if opts.Filename != "" {
		params["filename"] = opts.Filename
	}

	return s.Action(support.FirstOr([]string{opts.Name}, "export")).Label(s.trans("action.export")).Custom(actionspkg.ExportHandler, params)
}

func keyOf(fn func(*Ctx, []any) error) RecordFunc {
	return func(ctx *ActionCtx) (*actionspkg.Effects, error) {
		key := ctx.Key()
		if key == nil {
			return nil, errors.New("panel: no row key")
		}

		return nil, fn(ctx.Ctx, []any{key})
	}
}

func selectionOf(fn func(*Ctx, []any) error) RecordFunc {
	return func(ctx *ActionCtx) (*actionspkg.Effects, error) { return nil, fn(ctx.Ctx, ctx.Selection) }
}

// RestoreAction restores a trashed row.
func (s *PageBuilder) RestoreAction(driver actionspkg.SoftDeleteDriver) *ActionBuilder {
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("restore.notify.success")).RefreshTable()
	}

	return s.RecordAction("restore", keyOf(func(ctx *Ctx, keys []any) error { return driver.Restore(ctx, keys) }), tail).Label(s.trans("action.restore")).Color("gray")
}

// BulkRestoreAction restores the trashed selection.
func (s *PageBuilder) BulkRestoreAction(driver actionspkg.SoftDeleteDriver) *ActionBuilder {
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("restore.notify.bulk_success")).RefreshTable()
	}

	return s.BulkRecordAction("restoreSelected", selectionOf(func(ctx *Ctx, keys []any) error { return driver.Restore(ctx, keys) }), tail).Label(s.trans("action.restore")).Color("gray")
}

// ForceDeleteAction permanently deletes a trashed row.
func (s *PageBuilder) ForceDeleteAction(driver actionspkg.SoftDeleteDriver) *ActionBuilder {
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("force_delete.notify.success")).RefreshTable()
	}

	return s.confirmForce(s.RecordAction("forceDelete", keyOf(func(ctx *Ctx, keys []any) error { return driver.ForceDelete(ctx, keys) }), tail))
}

// BulkForceDeleteAction permanently deletes the trashed selection.
func (s *PageBuilder) BulkForceDeleteAction(driver actionspkg.SoftDeleteDriver) *ActionBuilder {
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("force_delete.notify.bulk_success")).RefreshTable()
	}

	return s.confirmForce(s.BulkRecordAction("forceDeleteSelected", selectionOf(func(ctx *Ctx, keys []any) error { return driver.ForceDelete(ctx, keys) }), tail))
}

func (s *PageBuilder) confirmForce(a *ActionBuilder) *ActionBuilder {
	return a.Label(s.trans("action.force_delete")).Color("danger").
		Confirm(s.trans("force_delete.confirm.title"), s.trans("force_delete.confirm.body"))
}

// SoftDeletes prepends Active / Trashed / All tabs and appends restore and force-delete
// row and bulk actions; call it after the table's own Tabs, RowActions and BulkActions.
func (s *PageBuilder) SoftDeletes(table *TableBuilder, driver actionspkg.SoftDeleteDriver) *TableBuilder {
	if driver == nil {
		panic(fmt.Sprintf("panel: SoftDeletes on table %q needs a driver", table.Name()))
	}
	tabs := []*tablepkg.Tab[*Ctx]{
		tablepkg.NewTab[*Ctx]("active").Label(s.trans("table.tabs.active")).Query(func(ctx *Ctx, query any) (any, error) { return driver.Active(ctx, query) }),
		tablepkg.NewTab[*Ctx]("trashed").Label(s.trans("table.tabs.trashed")).Query(func(ctx *Ctx, query any) (any, error) { return driver.Trashed(ctx, query) }),
		tablepkg.NewTab[*Ctx]("withTrashed").Label(s.trans("table.tabs.all")).Query(func(ctx *Ctx, query any) (any, error) { return driver.WithTrashed(ctx, query) }),
	}
	table.Tabs(append(tabs, table.tabs...)...)
	rowActions := append(nodeList(table.Option("rowActions")), s.RestoreAction(driver), s.ForceDeleteAction(driver))
	bulkActions := append(nodeList(table.Option("bulkActions")), s.BulkRestoreAction(driver), s.BulkForceDeleteAction(driver))

	return table.RowActions(rowActions...).BulkActions(bulkActions...)
}
