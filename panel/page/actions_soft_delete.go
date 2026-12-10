package page

import (
	"fmt"
	actionspkg "go.feluqa.numerimondes.com/actions"
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"

	tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"

	tablepkg "go.feluqa.numerimondes.com/tables"
)

// RestoreAction restores a trashed row.
func (s *PageBuilder) RestoreAction(driver actionspkg.SoftDeleteDriver) *actionview.ActionBuilder {
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("restore.notify.success")).RefreshTable()
	}

	return s.RecordAction("restore", keyOf(func(ctx *request.Ctx, keys []any) error { return driver.Restore(ctx, keys) }), tail).Label(s.trans("action.restore")).Color("gray")
}

// BulkRestoreAction restores the trashed selection.
func (s *PageBuilder) BulkRestoreAction(driver actionspkg.SoftDeleteDriver) *actionview.ActionBuilder {
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("restore.notify.bulk_success")).RefreshTable()
	}

	return s.BulkRecordAction("restoreSelected", selectionOf(func(ctx *request.Ctx, keys []any) error { return driver.Restore(ctx, keys) }), tail).Label(s.trans("action.restore")).Color("gray")
}

// ForceDeleteAction permanently deletes a trashed row.
func (s *PageBuilder) ForceDeleteAction(driver actionspkg.SoftDeleteDriver) *actionview.ActionBuilder {
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("force_delete.notify.success")).RefreshTable()
	}

	return s.confirmForce(s.RecordAction("forceDelete", keyOf(func(ctx *request.Ctx, keys []any) error { return driver.ForceDelete(ctx, keys) }), tail))
}

// BulkForceDeleteAction permanently deletes the trashed selection.
func (s *PageBuilder) BulkForceDeleteAction(driver actionspkg.SoftDeleteDriver) *actionview.ActionBuilder {
	tail := func() *actionspkg.Effects {
		return actionspkg.NewEffects().Notify(s.trans("force_delete.notify.bulk_success")).RefreshTable()
	}

	return s.confirmForce(s.BulkRecordAction("forceDeleteSelected", selectionOf(func(ctx *request.Ctx, keys []any) error { return driver.ForceDelete(ctx, keys) }), tail))
}

func (s *PageBuilder) confirmForce(a *actionview.ActionBuilder) *actionview.ActionBuilder {
	return a.Label(s.trans("action.force_delete")).Color("danger").
		Confirm(s.trans("force_delete.confirm.title"), s.trans("force_delete.confirm.body"))
}

// SoftDeletes prepends Active / Trashed / All tabs and appends restore and force-delete
// row and bulk actions; call it after the table's own Tabs, RowActions and BulkActions.
func (s *PageBuilder) SoftDeletes(table *tableview.TableBuilder, driver actionspkg.SoftDeleteDriver) *tableview.TableBuilder {
	if driver == nil {
		panic(fmt.Sprintf("panel: SoftDeletes on table %q needs a driver", table.Name()))
	}
	tabs := []*tablepkg.Tab[*request.Ctx]{
		tablepkg.NewTab[*request.Ctx]("active").Label(s.trans("table.tabs.active")).Query(func(ctx *request.Ctx, query any) (any, error) { return driver.Active(ctx, query) }),
		tablepkg.NewTab[*request.Ctx]("trashed").Label(s.trans("table.tabs.trashed")).Query(func(ctx *request.Ctx, query any) (any, error) { return driver.Trashed(ctx, query) }),
		tablepkg.NewTab[*request.Ctx]("withTrashed").Label(s.trans("table.tabs.all")).Query(func(ctx *request.Ctx, query any) (any, error) { return driver.WithTrashed(ctx, query) }),
	}
	table.Tabs(append(tabs, table.TabItems...)...)
	rowActions := append(wire.NodeList(table.Option("rowActions")), s.RestoreAction(driver), s.ForceDeleteAction(driver))
	bulkActions := append(wire.NodeList(table.Option("bulkActions")), s.BulkRestoreAction(driver), s.BulkForceDeleteAction(driver))

	return table.RowActions(rowActions...).BulkActions(bulkActions...)
}
