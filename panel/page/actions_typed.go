package page

import support "go.feluqa.numerimondes.com/support"
import (
	actionspkg "go.feluqa.numerimondes.com/actions"
	querydata "go.feluqa.numerimondes.com/data"
	formspkg "go.feluqa.numerimondes.com/forms"
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
	formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
	tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
	"go.feluqa.numerimondes.com/panel/dsl/wire"
	"go.feluqa.numerimondes.com/panel/request"
	supportformat "go.feluqa.numerimondes.com/support/format"
	"go.laravel.com/model"
	"reflect"
)

// RowAction is a row action on a TableFor[T] table: fn gets the clicked
// record, loaded inside the table's scope. Nil effects notify and refresh.
func (s *PageBuilder) RowAction[T any](name string, fn func(ctx *actionview.ActionCtx, record T) (*actionspkg.Effects, error)) *actionview.ActionBuilder {
	a := s.Action(name)
	tail := s.tailOr(nil, "action.done")

	return a.Handle(func(ctx *actionview.ActionCtx) (actionspkg.Outcome, error) {
		record, err := rowRecord[T](s, ctx, a)
		if err != nil {
			return nil, err
		}
		effects, err := fn(ctx, record)
		if err != nil || effects != nil {
			return actionspkg.EffectsOrNil(effects), err
		}

		return tail(), nil
	}, actionspkg.NeedRow)
}

// BulkAction is a bulk action on a TableFor[T] table: fn gets the selection
// as the table's scoped model query, the checked keys or, when the user picked
// every matching row, the table's tab, search and filters.
func (s *PageBuilder) BulkAction[T any](name string, fn func(ctx *actionview.ActionCtx, records *model.Builder[T]) (*actionspkg.Effects, error)) *actionview.ActionBuilder {
	a := s.Action(name)
	tail := s.tailOr(nil, "action.done")

	return a.Handle(func(ctx *actionview.ActionCtx) (actionspkg.Outcome, error) {
		if len(ctx.Selection) == 0 && !ctx.AllMatching {
			return actionspkg.NewEffects().Notify(ctx.Trans("table.nothing_selected"), "warning"), nil
		}
		records, err := bulkRecords[T](s, ctx, a)
		if err != nil {
			return nil, err
		}
		effects, err := fn(ctx, records)
		if err != nil || effects != nil {
			return actionspkg.EffectsOrNil(effects), err
		}

		return tail(), nil
	}, actionspkg.NeedSelection)
}

// ownerTable is the reachable TableFor[T] table holding action among its
// row (or bulk) actions; a page without one has no such record to act on.
func ownerTable[T any](s *PageBuilder, ctx *request.Ctx, action *actionview.ActionBuilder, bulk bool) (*tableview.TableBuilder, error) {
	typ := reflect.TypeFor[T]()
	key := "rowActions"
	if bulk {
		key = "bulkActions"
	}
	for _, name := range support.SortedKeys(s.tables) {
		t, ok := s.ReachableTable(ctx, name)
		if !ok || t.Model == nil || t.Model.Meta.Type != typ {
			continue
		}
		if holdsAction(ctx, wire.AsList(t.Option(key)), action) {
			return t, nil
		}
	}

	return nil, request.NotFound("Action \"" + action.Name() + "\" belongs to no " + typ.String() + " table on this page.")
}

func holdsAction(ctx *request.Ctx, roots []any, action *actionview.ActionBuilder) bool {
	pending := wire.IncludedList(ctx, roots)
	for len(pending) > 0 {
		node := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if node == any(action) {
			return true
		}
		pending = append(pending, wire.IncludedList(ctx, formsview.ActionSearchChildren(node))...)
	}

	return false
}

// rowRecord is the clicked row's record inside its table's scope, checked.
func rowRecord[T any](s *PageBuilder, ctx *actionview.ActionCtx, owner *actionview.ActionBuilder) (T, error) {
	var zero T
	t, err := ownerTable[T](s, ctx.Ctx, owner, false)
	if err != nil {
		return zero, err
	}
	key := ctx.Key()
	if !querydata.IsKeyValue(key) {
		return zero, request.Unprocessable("Missing record id.")
	}
	record, err := tableview.BuilderFor[T](t).Find(ctx, supportformat.ToString(key))
	if err != nil {
		return zero, tableview.NotFoundRecord(err)
	}

	return record, owner.CheckRecord(ctx, record)
}

func bulkRecords[T any](s *PageBuilder, ctx *actionview.ActionCtx, owner *actionview.ActionBuilder) (*model.Builder[T], error) {
	t, err := ownerTable[T](s, ctx.Ctx, owner, true)
	if err != nil {
		return nil, err
	}
	meta := t.Model.Meta
	scoped := tableview.BuilderFor[T](t)
	if !ctx.AllMatching {
		return scoped.WhereIn(meta.Key, ctx.Selection), nil
	}
	matching, err := ctx.Records()
	if err != nil {
		return nil, err
	}
	q, err := querydata.Query(matching)
	if err != nil {
		return nil, err
	}

	return scoped.WhereIn(meta.Key, q.Reselect(meta.Table+"."+meta.Key)), nil
}

// EditFor configures EditActionFor: Fill maps the record to the form's data
// (nil sends the record itself); Save gets the record and the typed input.
type EditFor[T, F any] struct {
	Form                  *formsview.FormBuilder
	Fill                  func(record T) F
	Save                  func(ctx *actionview.ActionCtx, record T, in F) (*actionspkg.Effects, error)
	Name, Title, SaveName string
}

// EditActionFor is EditAction on a TableFor[T] table: the modal loads the
// clicked record in the table's scope and Save gets it with the typed input.
func (s *PageBuilder) EditActionFor[T, F any](opts EditFor[T, F]) *actionview.ActionBuilder {
	opts.Form.ExpectInput(reflect.TypeFor[F]())
	var edit *actionview.ActionBuilder
	load := func(ctx *actionview.ActionCtx) (map[string]any, error) {
		record, err := rowRecord[T](s, ctx, edit)
		if err != nil {
			return nil, err
		}
		if opts.Fill == nil {
			return formspkg.RecordOf(record)
		}

		return formspkg.RecordOf(opts.Fill(record))
	}
	save := func(ctx *actionview.ActionCtx) (*actionspkg.Effects, error) {
		record, err := rowRecord[T](s, ctx, edit)
		if err != nil {
			return nil, err
		}
		in, err := formspkg.DecodeData[F](ctx.Ctx, ctx.Form)
		if err != nil {
			return nil, err
		}

		return opts.Save(ctx, record, in)
	}
	edit = s.EditAction(EditOpts{Form: opts.Form, Load: load, Save: save, Name: opts.Name, Title: opts.Title, SaveName: opts.SaveName})

	return edit
}

// ViewFor configures ViewActionFor: Fill maps the record to the data the
// body's DisplayValue nodes read (nil sends the record itself).
type ViewFor[T any] struct {
	Body        wire.Node
	Fill        func(record T) any
	Name, Title string
}

// ViewActionFor is ViewAction on a TableFor[T] table, loading the record in scope.
func (s *PageBuilder) ViewActionFor[T any](opts ViewFor[T]) *actionview.ActionBuilder {
	var view *actionview.ActionBuilder
	load := func(ctx *actionview.ActionCtx) (map[string]any, error) {
		record, err := rowRecord[T](s, ctx, view)
		if err != nil {
			return nil, err
		}
		if opts.Fill == nil {
			return formspkg.RecordOf(record)
		}

		return formspkg.RecordOf(opts.Fill(record))
	}
	view = s.ViewAction(ViewOpts{Load: load, Body: opts.Body, Name: opts.Name, Title: opts.Title})

	return view
}

// CreateFor configures CreateActionFor: Store gets the typed input.
type CreateFor[F any] struct {
	Form          *formsview.FormBuilder
	Store         func(ctx *actionview.ActionCtx, in F) (*actionspkg.Effects, error)
	DefaultRecord map[string]any
	Name, Title   string
}

// CreateActionFor is CreateAction with typed input.
func (s *PageBuilder) CreateActionFor[F any](opts CreateFor[F]) *actionview.ActionBuilder {
	opts.Form.ExpectInput(reflect.TypeFor[F]())
	store := func(ctx *actionview.ActionCtx) (*actionspkg.Effects, error) {
		in, err := formspkg.DecodeData[F](ctx.Ctx, ctx.Form)
		if err != nil {
			return nil, err
		}

		return opts.Store(ctx, in)
	}

	return s.CreateAction(CreateOpts{Form: opts.Form, Store: store, DefaultRecord: opts.DefaultRecord, Name: opts.Name, Title: opts.Title})
}
