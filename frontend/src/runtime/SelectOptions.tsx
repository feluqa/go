import React, { useEffect, useState } from 'react'
import { readPath } from './conditions'
import type { Choice, SelectOptionsResponse } from './contract'
import { postJSON } from './jsonRequest'

export function SelectOptions({ attributes, apiBase, fieldPath, dependencies, state, initial, multiple, onValue }: {
  attributes: React.SelectHTMLAttributes<HTMLSelectElement>
  apiBase: string
  fieldPath: string
  dependencies: string[]
  state: Record<string, unknown>
  initial: Choice[]
  multiple: boolean
  onValue: (value: string | string[]) => void
}) {
  const [search, setSearch] = useState('')
  const deps = JSON.stringify(Object.fromEntries(dependencies.map((key) => [key, readPath(state, key)])))
  const [result, setResult] = useState<{ key: string; options: Choice[]; error?: string }>()
  const key = JSON.stringify([apiBase, fieldPath, deps, search])
  const changedDependencies = React.useRef(deps)

  useEffect(() => {
    if (changedDependencies.current === deps) return
    changedDependencies.current = deps
    onValue(multiple ? [] : '')
  }, [deps, onValue, multiple])

  useEffect(() => {
    const controller = new AbortController()
    const timer = setTimeout(async () => {
      try {
        const response = await postJSON(`${apiBase}/select-options/${encodeURIComponent(fieldPath)}`, { deps: JSON.parse(deps), search }, controller.signal)
        if (!response.ok) throw new Error('Unable to load choices.')
        const data = await response.json() as SelectOptionsResponse
        if (!controller.signal.aborted) setResult({ key, options: data.options })
      } catch {
        if (!controller.signal.aborted) setResult({ key, options: [], error: 'Unable to load choices.' })
      }
    }, search ? 150 : 0)
    return () => { clearTimeout(timer); controller.abort() }
  }, [key, apiBase, fieldPath, deps, search])

  const entries = result?.key === key ? result.options : []
  const choices = new Map<string, Choice>()
  const selected = Array.isArray(attributes.value) ? attributes.value : [attributes.value]
  for (const value of selected) {
    if (value !== undefined && value !== '') choices.set(String(value), initial.find((item) => String(item.value) === String(value)) ?? { value: String(value), label: String(value) })
  }
  for (const entry of entries) choices.set(String(entry.value), entry)

  return <>
    <input type="search" aria-label={`Search ${attributes.name ?? 'options'}`} disabled={attributes.disabled} value={search} onChange={(event) => setSearch(event.target.value)} maxLength={256} />
    <select {...attributes} multiple={multiple} onChange={(event) => onValue(multiple ? Array.from(event.target.selectedOptions, (item) => item.value) : event.target.value)}>
      {!multiple && <option value="">Select</option>}
      {Array.from(choices.values(), ({ value, label }) => <option value={value} key={String(value)}>{label}</option>)}
    </select>
    {result?.key === key && result.error && <p role="alert">{result.error}</p>}
  </>
}
