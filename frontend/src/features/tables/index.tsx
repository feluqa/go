import React, { useCallback, useEffect, useMemo, useState } from 'react'
import {
  flexRender,
  getCoreRowModel,
  getFilteredRowModel,
  getPaginationRowModel,
  getSortedRowModel,
  useReactTable,
  type ColumnDef,
  type CellContext,
  type SortingState,
} from '@tanstack/react-table'

type Node = { kind: string; name?: string; options?: Record<string, any> }
type Row = Record<string, any>
type Props = { node: Node; apiBase: string }

function messageOf(value: unknown): string {
  if (value && typeof value === 'object' && 'message' in value) return String((value as { message: unknown }).message)
  return 'The table request failed.'
}

export function TableRenderer({ node, apiBase }: Props) {
  const options = node.options ?? {}
  const name = String(node.name ?? options.name ?? '')
  const pageSize = options.pagination?.perPage ?? 25
  const [rows, setRows] = useState<Row[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [perPage, setPerPage] = useState<number>(pageSize)
  const [search, setSearch] = useState('')
  const [sort, setSort] = useState(String(options.defaultSort ?? ''))
  const [desc, setDesc] = useState(options.defaultSortDirection !== 'asc')
  const [sorting, setSorting] = useState<SortingState>(sort ? [{ id: sort, desc }] : [])
  const [selected, setSelected] = useState<Record<string, boolean>>({})
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [reload, setReload] = useState(0)
  const [dragged, setDragged] = useState<string | null>(null)
  const [reordering, setReordering] = useState(false)

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    const query = new URLSearchParams({ page: String(page), perPage: String(perPage) })
    if (search) query.set('search', search)
    if (sort) {
      query.set('sort', sort)
      query.set('dir', desc ? 'desc' : 'asc')
    }
    try {
      const response = await fetch(`${apiBase}/tables/${encodeURIComponent(name)}?${query}`, { headers: { Accept: 'application/json' } })
      const payload = await response.json()
      if (!response.ok) throw new Error(messageOf(payload))
      const result = payload.data ?? payload
      setRows(result.data ?? [])
      setTotal(result.total ?? 0)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'The table request failed.')
    } finally {
      setLoading(false)
    }
  }, [apiBase, desc, name, page, perPage, reload, search, sort])

  useEffect(() => { void load() }, [load])
  useEffect(() => {
    const refresh = (event: Event) => {
      const tableName = (event as CustomEvent<{ table?: string }>).detail?.table
      if (!tableName || tableName === name) setReload((value) => value + 1)
    }
    window.addEventListener('feluqa:refreshTable', refresh)
    return () => window.removeEventListener('feluqa:refreshTable', refresh)
  }, [name])

  const columns = useMemo<ColumnDef<Row>[]>(() => (options.columns ?? []).map((column: any) => ({
    id: String(column.name),
    accessorFn: (row: Row) => row[column.name],
    header: () => {
      if (!column.sortable) return column.label ?? column.name
      return <button type="button" className="fu-table-sort" onClick={() => {
        const nextDesc = sort === column.name ? !desc : true
        setSort(column.name)
        setDesc(nextDesc)
        setSorting([{ id: column.name, desc: nextDesc }])
        setPage(1)
      }}>{column.label ?? column.name}{sort === column.name ? (desc ? ' ↓' : ' ↑') : ''}</button>
    },
    cell: (context: CellContext<Row, any>) => <span>{context.getValue() == null ? '' : String(context.getValue())}</span>,
    enableSorting: column.sortable === true,
  })), [desc, options.columns, sort])

  const table = useReactTable({
    data: rows,
    columns,
    getRowId: (row) => String(row._key ?? row.id),
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
    getFilteredRowModel: getFilteredRowModel(),
    getPaginationRowModel: getPaginationRowModel(),
    enableRowSelection: true,
    manualSorting: true,
    manualPagination: true,
    pageCount: Math.max(1, Math.ceil(total / perPage)),
    state: { sorting, rowSelection: selected },
    onSortingChange: setSorting,
    onRowSelectionChange: setSelected,
  })

  const runAction = async (action: Node, row?: Row, selection?: any[]) => {
    const actionName = String(action.name ?? '')
    const spec = action.options?.spec ?? {}
    if (spec.type === 'visit' && spec.href) {
      window.location.assign(String(spec.href).replaceAll('{row._key}', String(row?._key ?? '')))
      return
    }
    if (spec.type !== 'server') return
    const response = await fetch(`${apiBase}/actions/${encodeURIComponent(actionName)}`, {
      method: 'POST',
      headers: { Accept: 'application/json', 'Content-Type': 'application/json', 'X-Requested-With': 'XMLHttpRequest' },
      body: JSON.stringify({ payload: { ...(row ? { row } : {}), ...(selection ? { selection, bulk: { table: name } } : {}) } }),
    })
    const payload = await response.json().catch(() => ({}))
    if (!response.ok) throw new Error(messageOf(payload))
    setSelected({})
    setReload((value) => value + 1)
  }

  const actions = (items: Node[], row?: Row) => items.map((action) => (
    <button key={action.name} className="fu-button fu-button-outline" type="button" onClick={() => {
      void runAction(action, row).catch((reason) => setError(reason instanceof Error ? reason.message : 'The action failed.'))
    }}>{action.options?.label ?? action.name}</button>
  ))

  const selectedRows = table.getSelectedRowModel().rows
  const bulkSelection = selectedRows.map((item) => item.original._key ?? item.id)
  const pageCount = Math.max(1, Math.ceil(total / perPage))

  async function moveRow(from: string, to: string) {
    if (!options.reorder || from === to || reordering) return
    const before = rows
    const next = [...rows]
    const source = next.findIndex((row) => String(row._key ?? row.id) === from)
    const target = next.findIndex((row) => String(row._key ?? row.id) === to)
    if (source < 0 || target < 0) return
    const [item] = next.splice(source, 1)
    next.splice(target, 0, item)
    setRows(next)
    setReordering(true)
    try {
      const response = await fetch(`${apiBase}/tables/${encodeURIComponent(name)}/reorder`, {
        method: 'POST',
        headers: { Accept: 'application/json', 'Content-Type': 'application/json', 'X-Requested-With': 'XMLHttpRequest' },
        body: JSON.stringify({ ids: next.map((row) => row._key ?? row.id) }),
      })
      const payload = await response.json().catch(() => ({}))
      if (!response.ok) throw new Error(messageOf(payload))
    } catch (reason) {
      setRows(before)
      setError(reason instanceof Error ? reason.message : 'The row order could not be saved.')
    } finally { setReordering(false); setDragged(null) }
  }

  return <section className="fu-table" aria-label={String(options.label ?? name)}>
    <div className="fu-table-toolbar">
      {options.searchInput !== false && <input aria-label="Search rows" placeholder={options.searchPlaceholder ?? 'Search…'} value={search} onChange={(event) => { setSearch(event.target.value); setPage(1) }} />}
      <div className="fu-table-actions">{actions(options.headerActions ?? [])}</div>
    </div>
    {selectedRows.length > 0 && <div className="fu-table-bulk" aria-live="polite"><span>{selectedRows.length} selected</span>{(options.bulkActions ?? []).map((action: Node) => <button key={action.name} className="fu-button fu-button-outline" type="button" onClick={() => {
      void runAction(action, undefined, bulkSelection).catch((reason) => setError(reason instanceof Error ? reason.message : 'The action failed.'))
    }}>{action.options?.label ?? action.name}</button>)}</div>}
    {error && <p className="fu-field-error" role="alert">{error}</p>}
    <div className="fu-table-scroll"><table><thead>{table.getHeaderGroups().map((group) => <tr key={group.id}>
      <th><input type="checkbox" aria-label="Select all rows" checked={table.getIsAllPageRowsSelected()} onChange={table.getToggleAllPageRowsSelectedHandler()} /></th>
      {group.headers.map((header) => <th key={header.id}>{header.isPlaceholder ? null : flexRender(header.column.columnDef.header, header.getContext())}</th>)}
      {(options.rowActions ?? []).length > 0 && <th>Actions</th>}
    </tr>)}</thead><tbody>
      {loading && <tr><td colSpan={columns.length + 2}>Loading…</td></tr>}
      {!loading && table.getRowModel().rows.map((row) => <tr key={row.id} draggable={Boolean(options.reorder)} onDragStart={() => setDragged(row.id)} onDragOver={(event) => { if (options.reorder) event.preventDefault() }} onDrop={(event) => { event.preventDefault(); if (dragged) void moveRow(dragged, row.id) }} aria-busy={reordering || undefined}>
        <td><input type="checkbox" aria-label={`Select row ${row.id}`} checked={row.getIsSelected()} onChange={row.getToggleSelectedHandler()} /></td>
        {row.getVisibleCells().map((cell) => <td key={cell.id}>{flexRender(cell.column.columnDef.cell, cell.getContext())}</td>)}
        {(options.rowActions ?? []).length > 0 && <td>{actions(options.rowActions, row.original)}</td>}
      </tr>)}
      {!loading && rows.length === 0 && <tr><td colSpan={columns.length + 2}>{options.emptyState ?? 'No results.'}</td></tr>}
    </tbody></table></div>
    <footer className="fu-table-pagination"><span>{total} results</span><label>Rows per page <select value={perPage} onChange={(event) => { setPerPage(Number(event.target.value)); setPage(1) }}>{(options.pagination?.options ?? [10, 25, 50, 100]).map((size: number) => <option key={size} value={size}>{size}</option>)}</select></label>
      <button type="button" className="fu-button fu-button-outline" disabled={page <= 1 || loading} onClick={() => setPage((value) => value - 1)}>Back</button><span>Page {page} of {pageCount}</span>
      <button type="button" className="fu-button fu-button-outline" disabled={page >= pageCount || loading} onClick={() => setPage((value) => value + 1)}>Next</button>
    </footer>
  </section>
}
