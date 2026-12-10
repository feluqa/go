package tables

import (
	querydata "go.feluqa.numerimondes.com/data"
	formsview "go.feluqa.numerimondes.com/panel/dsl/forms"
	"go.feluqa.numerimondes.com/panel/request"
	"go.feluqa.numerimondes.com/tables"
)

// ProjectTableRows projects visible table columns and row metadata for the client.
func ProjectTableRows(ctx *request.Ctx, table *TableBuilder, rows []tables.Row, keyName string) []tables.Row {
	columns := table.VisibleColumns(ctx)
	values := table.VisibleLeafColumns(ctx)
	metadata := make([]tables.ProjectionColumn, 0, len(columns))
	for _, c := range columns {
		metadata = append(metadata, projectionColumn(c))
		for _, child := range c.GroupColumns() {
			metadata = append(metadata, projectionColumn(child))
		}
	}
	projectedColumns := make([]tables.ProjectionColumn, 0, len(values))
	for _, col := range values {
		column := projectionColumn(col)
		if link := col.LinkClosure(); link != nil {
			column.Link = func(row tables.Row) any { return link(row) }
		} else {
			column.Resolve = func(row tables.Row) any {
				return CellValue(ctx, col, querydata.Get(row, col.Name()), row)
			}
		}
		projectedColumns = append(projectedColumns, column)
	}
	return tables.ProjectRows(rows, tables.RowProjection{
		Key: keyName, Group: table.GroupsColumn(), Columns: projectedColumns,
		Metadata: metadata, RecordURL: table.RecordURLResolver(),
	})
}

func projectionColumn(col *Column) tables.ProjectionColumn {
	return tables.ProjectionColumn{
		Name: col.Name(), Tooltip: col.TooltipClosure(), Description: col.DescriptionClosure(),
	}
}

// CellValue translates and formats a cell, preserving editable values.
func CellValue(ctx *request.Ctx, col *Column, raw any, row tables.Row) any {
	value := raw
	if col.IsTranslatable() {
		value = formsview.PickTranslation(ctx, raw)
	}
	if col.IsEditable() {
		return value
	}
	if format := col.FormatClosure(); format != nil {
		return format(value, row)
	}

	return ctx.ApplyKindFormat(col.KindName(), col.KindMeta(), value)
}
