import React, { useState } from 'react'

type Props = { name: string; options: Record<string, any>; apiBase: string; value: any; onChange: (value: any) => void }

export function UploadField({ name, options, apiBase, value, onChange }: Props) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const files = Array.isArray(value) ? value : value ? [value] : []
  async function upload(fileList: FileList | null) {
    if (!fileList?.length) return
    setBusy(true)
    setError('')
    try {
      const endpoint = `${window.location.pathname.replace(/\/$/, '')}/uploads/${encodeURIComponent(name)}`
      const uploaded: any[] = []
      for (const file of Array.from(fileList)) {
        const body = new FormData()
        body.append('file', file)
        const response = await fetch(endpoint, { method: 'POST', body, headers: { Accept: 'application/json', 'X-Requested-With': 'XMLHttpRequest' } })
        const result = await response.json().catch(() => ({}))
        if (!response.ok) throw new Error(String(result.message ?? 'Upload failed.'))
        uploaded.push(result.data ?? result)
      }
      onChange(options.multiple ? [...files, ...uploaded] : uploaded[0])
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Upload failed.')
    } finally { setBusy(false) }
  }
  return <div className="fu-upload-field">
    <input id={name} name={name} type="file" accept={options.accept} multiple={options.multiple === true} disabled={busy} onChange={(event) => void upload(event.target.files)} />
    {busy && <p role="status">Uploading…</p>}
    {error && <p role="alert" className="fu-field-error">{error}</p>}
    {files.map((file: any, index: number) => <a key={file.path ?? index} href={file.url ?? `${apiBase}/uploads/${encodeURIComponent(name)}/view?path=${encodeURIComponent(file.path ?? '')}`}>{file.name ?? file.path ?? 'Uploaded file'}</a>)}
  </div>
}
