package page

import (
	tableview "go.feluqa.numerimondes.com/panel/dsl/tables"
)

// Table registers a request-aware table by name.
func (s *PageBuilder) Table(name string) *tableview.TableBuilder {
	return register(s, kindTable, s.tables, name, tableview.NewTable(name))
}

// TableFor registers a table bound to a model.
func (s *PageBuilder) TableFor[T any](name ...string) *tableview.TableBuilder {
	t := tableview.NewModelTable[T](name...)
	return register(s, kindTable, s.tables, t.Name(), t)
}
