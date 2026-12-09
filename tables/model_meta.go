package tables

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

/* What a table reads from a go.laravel.com/model struct: its table, key, the
columns it may show, and the belongs_to / has_one relations a dotted column
reaches. The model package keeps its schema private, so this repeats its
naming rules (TableName(), db tags, foreign_key / owner_key / local_key). */

// ModelMeta is the table and relation metadata inferred from a model struct.
type ModelMeta struct {
	Type  reflect.Type
	Name  string
	Table string
	Key   string
	// keyIndex is the ID field's index path.
	KeyIndex []int
	// columns are the readable columns: every db column but json:"-" ones.
	Columns []string
	// hidden are the json:"-" columns: never a table column.
	Hidden    []string
	Relations map[string]ModelRelation
	// fields maps each column to its struct field index path.
	Fields map[string][]int
}

// ModelRelation describes a belongs_to or has_one model relation.
type ModelRelation struct {
	Name    string
	Kind    string
	Index   []int
	Related *ModelMeta
	// foreignKey / ownerKey as querydata.RelatedColumn reads them.
	ForeignKey, OwnerKey string
}

var modelMetas sync.Map

// ModelMetaOf reads a model type's metadata once; it panics on a type that is
// not a model struct with an ID field.
func ModelMetaOf(t reflect.Type) *ModelMeta {
	if m, ok := modelMetas.Load(t); ok {
		return m.(*ModelMeta)
	}
	m := readMeta(t)
	modelMetas.Store(t, m)
	m.Relations = relationsOfModel(m)

	return m
}

func readMeta(t reflect.Type) *ModelMeta {
	if t.Kind() != reflect.Struct {
		panic(fmt.Sprintf("tables: TableFor needs a model struct, got %s", t))
	}
	m := &ModelMeta{Type: t, Name: t.Name(), Table: db.TableName(t.Name()), Fields: map[string][]int{}}
	if named, ok := reflect.New(t).Interface().(interface{ TableName() string }); ok {
		m.Table = named.TableName()
	}
	id, hasID := t.FieldByName("ID")
	if !hasID {
		panic(fmt.Sprintf("tables: model %s has no ID field", t))
	}
	for _, f := range db.Fields(t) {
		field := t.FieldByIndex(f.Index)
		m.Fields[f.Column] = f.Index
		if slices.Equal(f.Index, id.Index) {
			m.Key, m.KeyIndex = f.Column, f.Index
		}
		if field.Tag.Get("json") == "-" {
			m.Hidden = append(m.Hidden, f.Column)

			continue
		}
		m.Columns = append(m.Columns, f.Column)
	}

	return m
}

func relationsOfModel(m *ModelMeta) map[string]ModelRelation {
	out := map[string]ModelRelation{}
	for i := range m.Type.NumField() {
		f := m.Type.Field(i)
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
		rel := ModelRelation{Name: db.ColumnName(f.Name), Kind: kind, Index: f.Index, Related: ModelMetaOf(f.Type.Elem())}
		if kind == "belongs_to" {
			rel.ForeignKey = cmp.Or(options["foreign_key"], rel.Name+"_id")
			rel.OwnerKey = cmp.Or(options["owner_key"], rel.Related.Key)
		} else {
			rel.ForeignKey = cmp.Or(options["foreign_key"], db.ColumnName(m.Name)+"_id")
			rel.OwnerKey = cmp.Or(options["local_key"], m.Key)
		}
		out[rel.Name] = rel
	}

	return out
}

func (m *ModelMeta) HasColumn(name string) bool { return slices.Contains(m.Columns, name) }

// relatedColumn is the querydata.RelatedColumn a dotted name (author.name) reads, or a
// reason it can't.
func (m *ModelMeta) RelatedColumn(name string) (*querydata.RelatedColumn, error) {
	relation, column, _ := strings.Cut(name, ".")
	rel, ok := m.Relations[relation]
	if !ok {
		return nil, fmt.Errorf("%s has no column %q and no belongs_to or has_one relation %q", m.Name, relation, relation)
	}
	if strings.Contains(column, ".") || !rel.Related.HasColumn(column) {
		return nil, fmt.Errorf("relation %q reaches %s, which has no column %q", relation, rel.Related.Name, column)
	}

	return &querydata.RelatedColumn{
		Relation: relation, Table: rel.Related.Table, Column: column,
		ForeignKey: rel.ForeignKey, OwnerKey: rel.OwnerKey, HasOne: rel.Kind == "has_one",
	}, nil
}

// knows reports a column the model reads: own, a JSON path into one, or a
// related column.
func (m *ModelMeta) Knows(name string) error {
	head, _, dotted := strings.Cut(name, ".")
	if m.HasColumn(head) {
		return nil
	}
	if slices.Contains(m.Hidden, head) {
		return fmt.Errorf("%s.%s is json:\"-\", so it is never a table column", m.Name, head)
	}
	if !dotted {
		return fmt.Errorf("%s has no column %q; declare a computed column with Computed()", m.Name, name)
	}
	_, err := m.RelatedColumn(name)

	return err
}
