import React, { useCallback, useEffect, useState } from 'react'

type Node = { kind: string; name?: string; options?: Record<string, any> }
type Row = Record<string, any>
type Column = { name: string; label?: string; sortable?: boolean }
type Props = { node: Node; apiBase: string }

function messageOf(value: unknown): string {
  if (value && typeof value === 'object' && 'message' in value) return String((value as { message: unknown }).message)
  return 'The table request failed.'
}

function rowKey(row: Row): string {
  return String(row._key ?? row.id)
}

export function TableRenderer({ node, apiBase }: Props) {
  const options = node.options ?? {}
  const name = String(node.name ?? options.name ?? '')
  const [rows, setRows] = useState<Row[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [perPage, setPerPage] = useState<number>(options.pagination?.perPage ?? 25)
  const [search, setSearch] = useState('')
  const [sort, setSort] = useState(String(options.defaultSort ?? ''))
  const [desc, setDesc] = useState(options.defaultSortDirection !== 'asc')
  const [selected, setSelected] = useState<Record<string, boolean>>({})
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [reload, setReload] = useState(0)
  const [dragged, setDragged] = useState<string | null>(null)
  const [reordering, setReordering] = useState(false)
  const columns = (options.columns ?? []) as Column[]

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    const query = new URLSearchParams({ page: String(page), perPage: String(perPage) })
    if (search) query.set('search', search)
    if (sort) { query.set('sort', sort); query.set('dir', desc ? 'desc' : 'asc') }
    try {
      const response = await fetch(`${apiBase}/tables/${encodeURIComponent(name)}?${query}`, { headers: { Accept: 'application/json' } })
      const payload = await response.json()
      if (!response.ok) throw new Error(messageOf(payload))
      const result = payload.data ?? payload
      setRows(result.data ?? [])
      setTotal(result.total ?? 0)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'The table request failed.')
    } finally { setLoading(false) }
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

  const pageCount = Math.max(1, Math.ceil(total / perPage))
  const currentSelection = rows.filter((row) => selected[rowKey(row)])
  const allSelected = rows.length > 0 && currentSelection.length === rows.length
  const toggleAll = () => setSelected((currentSelection) => {
    const next = { ...currentSelection }
    for (const row of rows) {
      if (allSelected) delete next[rowKey(row)]
      else next[rowKey(row)] = true
    }
    return next
  })

  const runAction = async (action: Node, row?: Row, selection?: unknown[]) => {
    const actionName = String(action.name ?? '')
    const spec = action.options?.spec ?? {}
    if (spec.type === 'visit' && spec.href) {
      window.location.assign(String(spec.href).replaceAll('{row._key}', String(row?._key ?? '')))
      return
    }
    if (spec.type !== 'server') return
    const response = await fetch(`${apiBase}/actions/${encodeURIComponent(actionName)}`, {
      method: 'POST', headers: { Accept: 'application/json', 'Content-Type': 'application/json', 'X-Requested-With': 'XMLHttpRequest' },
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

  async function moveRow(from: string, to: string) {
    if (!options.reorder || from === to || reordering) return
    const before = rows
    const next = [...rows]
    const source = next.findIndex((row) => rowKey(row) === from)
    const target = next.findIndex((row) => rowKey(row) === to)
    if (source < 0 || target < 0) return
    const [item] = next.splice(source, 1)
    next.splice(target, 0, item)
    setRows(next)
    setReordering(true)
    try {
      const response = await fetch(`${apiBase}/tables/${encodeURIComponent(name)}/reorder`, {
        method: 'POST', headers: { Accept: 'application/json', 'Content-Type': 'application/json', 'X-Requested-With': 'XMLHttpRequest' },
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
    {currentSelection.length > 0 && <div className="fu-table-bulk" aria-live="polite"><span>{currentSelection.length} selected</span>{(options.bulkActions ?? []).map((action: Node) => <button key={action.name} className="fu-button fu-button-outline" type="button" onClick={() => {
      void runAction(action, undefined, currentSelection.map((row) => row._key ?? row.id)).catch((reason) => setError(reason instanceof Error ? reason.message : 'The action failed.'))
    }}>{action.options?.label ?? action.name}</button>)}</div>}
    {error && <p className="fu-field-error" role="alert">{error}</p>}
    <div className="fu-table-scroll"><table><thead><tr>
      <th><input type="checkbox" aria-label="Select all rows" checked={allSelected} onChange={toggleAll} /></th>
      {columns.map((column) => <th key={column.name}>{column.sortable ? <button type="button" className="fu-table-sort" onClick={() => {
        const nextDesc = sort === column.name ? !desc : true
        setSort(column.name); setDesc(nextDesc); setPage(1)
      }}>{column.label ?? column.name}{sort === column.name ? (desc ? ' ↓' : ' ↑') : ''}</button> : (column.label ?? column.name)}</th>)}
      {(options.rowActions ?? []).length > 0 && <th>Actions</th>}
    </tr></thead><tbody>
      {loading && <tr><td colSpan={columns.length + 2}>Loading…</td></tr>}
      {!loading && rows.map((row) => {
        const id = rowKey(row)
        return <tr key={id} draggable={Boolean(options.reorder)} onDragStart={() => setDragged(id)} onDragOver={(event) => { if (options.reorder) event.preventDefault() }} onDrop={(event) => { event.preventDefault(); if (dragged) void moveRow(dragged, id) }} aria-busy={reordering || undefined}>
          <td><input type="checkbox" aria-label={`Select row ${id}`} checked={Boolean(selected[id])} onChange={(event) => setSelected((currentSelection) => ({ ...currentSelection, [id]: event.target.checked }))} /></td>
          {columns.map((column) => <td key={column.name}><span>{row[column.name] == null ? '' : String(row[column.name])}</span></td>)}
          {(options.rowActions ?? []).length > 0 && <td>{actions(options.rowActions, row)}</td>}
        </tr>
      })}
      {!loading && rows.length === 0 && <tr><td colSpan={columns.length + 2}>{options.emptyState ?? 'No results.'}</td></tr>}
    </tbody></table></div>
    <footer className="fu-table-pagination"><span>{total} results</span><label>Rows per page <select value={perPage} onChange={(event) => { setPerPage(Number(event.target.value)); setPage(1) }}>{(options.pagination?.options ?? [10, 25, 50, 100]).map((size: number) => <option key={size} value={size}>{size}</option>)}</select></label>
      <button type="button" className="fu-button fu-button-outline" disabled={page <= 1 || loading} onClick={() => setPage((value) => value - 1)}>Back</button><span>Page {page} of {pageCount}</span>
      <button type="button" className="fu-button fu-button-outline" disabled={page >= pageCount || loading} onClick={() => setPage((value) => value + 1)}>Next</button>
    </footer>
  </section>
}
