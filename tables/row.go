package tables

import (
	"fmt"
	"reflect"
)

// Row is a projected table record keyed by column name.
type Row = map[string]any

// RowFunc computes a value from one projected row.
type RowFunc func(row Row) any

// recordKey holds a row's typed record server-side; row projection never ships it.
const recordKey = "\x00record"

// AttachRecord stores a typed record on its row server-side, where typed
// callbacks read it; the projection never ships it.
func AttachRecord(row Row, record any) { row[recordKey] = record }

// RecordAs is the row as a callback typed on T takes it: the map itself for
// Row, else the typed record attached server-side.
func RecordAs[T any](row Row) T {
	if same, ok := any(row).(T); ok {
		return same
	}
	record, ok := row[recordKey].(T)
	if !ok {
		panic(fmt.Sprintf("panel: no %s record on this row; typed callbacks need PageBuilder.TableFor[%[1]s]", reflect.TypeFor[T]()))
	}

	return record
}
