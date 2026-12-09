package panel

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"

	querydata "go.feluqa.numerimondes.com/data"
	"go.laravel.com/db"
)

/* What the panel reads from a go.laravel.com/model struct: its table, key, the
columns it may show, and the belongs_to / has_one relations a dotted column
reaches. The model package keeps its schema private, so this repeats its
naming rules (TableName(), db tags, foreign_key / owner_key / local_key). */

// modelMeta is one model type as a table sees it.
type modelMeta struct {
	typ   reflect.Type
	name  string
	table string
	key   string
	// keyIndex is the ID field's index path.
	keyIndex []int
	// columns are the readable columns: every db column but json:"-" ones.
	columns []string
	// hidden are the json:"-" columns: never a table column.
	hidden    []string
	relations map[string]modelRelation
	// fields maps each column to its struct field index path.
	fields map[string][]int
}

// modelRelation is a belongs_to or has_one field of a model.
type modelRelation struct {
	name    string
	kind    string
	index   []int
	related *modelMeta
	// foreignKey / ownerKey as querydata.RelatedColumn reads them.
	foreignKey, ownerKey string
}

var modelMetas sync.Map

// metaOf is the model type's metadata, read once; it panics on a type that is
// not a model struct with an ID field.
func metaOf(t reflect.Type) *modelMeta {
	if m, ok := modelMetas.Load(t); ok {
		return m.(*modelMeta)
	}
	m := readMeta(t)
	modelMetas.Store(t, m)
	m.relations = relationsOfModel(m)

	return m
}

func readMeta(t reflect.Type) *modelMeta {
	if t.Kind() != reflect.Struct {
		panic(fmt.Sprintf("panel: TableFor needs a model struct, got %s", t))
	}
	m := &modelMeta{typ: t, name: t.Name(), table: db.TableName(t.Name()), fields: map[string][]int{}}
	if named, ok := reflect.New(t).Interface().(interface{ TableName() string }); ok {
		m.table = named.TableName()
	}
	id, hasID := t.FieldByName("ID")
	if !hasID {
		panic(fmt.Sprintf("panel: model %s has no ID field", t))
	}
	for _, f := range db.Fields(t) {
		field := t.FieldByIndex(f.Index)
		m.fields[f.Column] = f.Index
		if slices.Equal(f.Index, id.Index) {
			m.key, m.keyIndex = f.Column, f.Index
		}
		if field.Tag.Get("json") == "-" {
			m.hidden = append(m.hidden, f.Column)

			continue
		}
		m.columns = append(m.columns, f.Column)
	}

	return m
}

func relationsOfModel(m *modelMeta) map[string]modelRelation {
	out := map[string]modelRelation{}
	for i := range m.typ.NumField() {
		f := m.typ.Field(i)
		tag, ok := f.Tag.Lookup("model")
		if !ok {
			continue
		}
		kind, opts, _ := strings.Cut(tag, ",")
		if kind != "belongs_to" && kind != "has_one" {
			continue
		}
		if f.Type.Kind() != reflect.Pointer || f.Type.Elem().Kind() != reflect.Struct {
			continue
		}
		options := map[string]string{}
		for opt := range strings.SplitSeq(opts, ",") {
			if key, value, found := strings.Cut(opt, "="); found {
				options[key] = value
			}
		}
		rel := modelRelation{name: db.ColumnName(f.Name), kind: kind, index: f.Index, related: metaOf(f.Type.Elem())}
		if kind == "belongs_to" {
			rel.foreignKey = cmp.Or(options["foreign_key"], rel.name+"_id")
			rel.ownerKey = cmp.Or(options["owner_key"], rel.related.key)
		} else {
			rel.foreignKey = cmp.Or(options["foreign_key"], db.ColumnName(m.name)+"_id")
			rel.ownerKey = cmp.Or(options["local_key"], m.key)
		}
		out[rel.name] = rel
	}

	return out
}

func (m *modelMeta) hasColumn(name string) bool { return slices.Contains(m.columns, name) }

// relatedColumn is the querydata.RelatedColumn a dotted name (author.name) reads, or a
// reason it can't.
func (m *modelMeta) relatedColumn(name string) (*querydata.RelatedColumn, error) {
	relation, column, _ := strings.Cut(name, ".")
	rel, ok := m.relations[relation]
	if !ok {
		return nil, fmt.Errorf("%s has no column %q and no belongs_to or has_one relation %q", m.name, relation, relation)
	}
	if strings.Contains(column, ".") || !rel.related.hasColumn(column) {
		return nil, fmt.Errorf("relation %q reaches %s, which has no column %q", relation, rel.related.name, column)
	}

	return &querydata.RelatedColumn{
		Relation: relation, Table: rel.related.table, Column: column,
		ForeignKey: rel.foreignKey, OwnerKey: rel.ownerKey, HasOne: rel.kind == "has_one",
	}, nil
}

// knows reports a column the model reads: own, a JSON path into one, or a
// related column.
func (m *modelMeta) knows(name string) error {
	head, _, dotted := strings.Cut(name, ".")
	if m.hasColumn(head) {
		return nil
	}
	if slices.Contains(m.hidden, head) {
		return fmt.Errorf("%s.%s is json:\"-\", so it is never a table column", m.name, head)
	}
	if !dotted {
		return fmt.Errorf("%s has no column %q; declare a computed column with Computed()", m.name, name)
	}
	_, err := m.relatedColumn(name)

	return err
}
