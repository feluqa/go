import React, { useCallback, useEffect, useState } from 'react'

type Node = { kind: string; name?: string; options?: Record<string, any> }
type Item = { id: number; name: string; mime: string; size: number; url: string; width?: number; height?: number; folderId?: number | null }
type Props = { node: Node; apiBase: string; value?: any; onChange?: (value: any) => void }

function messageOf(payload: any) { return String(payload?.message ?? 'The media request failed.') }
export function MediaLibrary({ node, apiBase, value, onChange }: Props) {
  const options = node.options ?? {}
  const [items, setItems] = useState<Item[]>([])
  const [folders, setFolders] = useState<any[]>([])
  const [folder, setFolder] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [selected, setSelected] = useState<number[]>(Array.isArray(value) ? value.map(Number) : value ? [Number(value)] : [])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [revision, setRevision] = useState(0)
  const endpoint = `${apiBase}/media`
  const load = useCallback(async () => {
    setBusy(true); setError('')
    try {
      const query = new URLSearchParams({ page: String(page), perPage: '24' })
      if (folder) query.set('folder', folder)
      if (search) query.set('search', search)
      const response = await fetch(`${endpoint}?${query}`, { headers: { Accept: 'application/json' } })
      const payload = await response.json()
      if (!response.ok) throw new Error(messageOf(payload))
      setItems(payload.data ?? []); setFolders(payload.folders ?? []); setTotal(Number(payload.total ?? 0))
    } catch (reason) { setError(reason instanceof Error ? reason.message : 'The media request failed.') }
    finally { setBusy(false) }
  }, [endpoint, folder, page, revision, search])
  useEffect(() => { void load() }, [load])
  function choose(item: Item) {
    const next = selected.includes(item.id) ? selected.filter((id) => id !== item.id) : options.multiple ? [...selected, item.id] : [item.id]
    setSelected(next); onChange?.(options.multiple ? next : next[0] ?? null)
  }
  async function upload(files: FileList | null) {
    if (!files?.length) return
    setBusy(true); setError('')
    try {
      for (const file of Array.from(files)) {
        const body = new FormData(); body.append('file', file); if (folder) body.append('folderId', folder)
        const response = await fetch(`${endpoint}/upload`, { method: 'POST', body, headers: { Accept: 'application/json', 'X-Requested-With': 'XMLHttpRequest' } })
        const payload = await response.json()
        if (!response.ok) throw new Error(messageOf(payload))
      }
      setRevision((value) => value + 1)
    } catch (reason) { setError(reason instanceof Error ? reason.message : 'Upload failed.') }
    finally { setBusy(false) }
  }
  async function createFolder() {
    const name = window.prompt('Folder name')?.trim()
    if (!name) return
    const response = await fetch(`${endpoint}/folders`, { method: 'POST', headers: { Accept: 'application/json', 'Content-Type': 'application/json', 'X-Requested-With': 'XMLHttpRequest' }, body: JSON.stringify({ name, parentId: folder || null }) })
    const payload = await response.json()
    if (!response.ok) { setError(messageOf(payload)); return }
    setRevision((value) => value + 1)
  }
  return <section className="fu-media-library" aria-label={String(options.label ?? 'Media library')}>
    <header className="fu-media-toolbar"><input aria-label="Search media" placeholder="Search media…" value={search} onChange={(event) => { setSearch(event.target.value); setPage(1) }} />
      <select aria-label="Media folder" value={folder} onChange={(event) => { setFolder(event.target.value); setPage(1) }}><option value="">All files</option>{folders.map((item: any) => <option key={item.id} value={item.id}>{item.name}</option>)}</select>
      <button type="button" className="fu-button fu-button-outline" onClick={createFolder}>New folder</button>
      <label className="fu-button">Upload<input hidden type="file" multiple onChange={(event) => void upload(event.target.files)} /></label>
    </header>
    {error && <p className="fu-field-error" role="alert">{error}</p>}
    {busy && <p role="status">Loading media…</p>}
    <div className="fu-media-grid">{items.map((item) => <button type="button" key={item.id} aria-pressed={selected.includes(item.id)} className="fu-media-item" onClick={() => choose(item)}>
      {item.mime.startsWith('image/') ? <img src={item.url} alt={item.name} loading="lazy" /> : <span className="fu-media-file">{item.mime}</span>}
      <span>{item.name}</span><small>{Math.ceil(item.size / 1024)} KB</small>
    </button>)}</div>
    {!busy && items.length === 0 && <p>No media found.</p>}
    <footer className="fu-media-pagination"><span>{total} files</span><button type="button" className="fu-button fu-button-outline" disabled={page <= 1 || busy} onClick={() => setPage((v) => v - 1)}>Back</button><span>Page {page}</span><button type="button" className="fu-button fu-button-outline" disabled={page * 24 >= total || busy} onClick={() => setPage((v) => v + 1)}>Next</button></footer>
  </section>
}
