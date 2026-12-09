import React, { Suspense, useContext } from 'react'
import { FormContext, PageContext, labelOf, type WireNode } from './contexts'
import { LazyMediaLibrary, LazyRichText, LazyUploadField } from './lazyFeatures'

export function FieldRenderer({ node }: { node: WireNode }) {
  const form = useContext(FormContext)
  const page = useContext(PageContext)
  const name = node.name ?? ''
  const options = node.options ?? {}
  const value = form?.data[name] ?? options.value ?? ''
  const error = form?.errors[name] ?? page.errors[name]
  if (node.kind === 'upload') return <div className="fu-field"><label className="fu-field-label" htmlFor={name}>{labelOf(node)}{options.required ? ' *' : ''}</label><Suspense fallback={<p role="status">Loading upload…</p>}><LazyUploadField node={node} name={name} options={options} apiBase={page.apiBase} value={value} onChange={(next: any) => form?.setData(name, next)} /></Suspense>{error && <p role="alert" className="fu-field-error">{error}</p>}</div>
  if (node.kind === 'media') return <div className="fu-field"><label className="fu-field-label" htmlFor={name}>{labelOf(node)}{options.required ? ' *' : ''}</label><Suspense fallback={<p role="status">Loading media…</p>}><LazyMediaLibrary node={node} apiBase={page.apiBase} value={value} onChange={(next: any) => form?.setData(name, next)} /></Suspense>{error && <p role="alert" className="fu-field-error">{error}</p>}</div>
  if (node.kind === 'richtext') return <div className="fu-field"><label className="fu-field-label" htmlFor={name}>{labelOf(node)}{options.required ? ' *' : ''}</label><Suspense fallback={<p role="status">Loading editor…</p>}><LazyRichText name={name} value={value} options={options} onChange={(next: any) => form?.setData(name, next)} /></Suspense>{error && <p role="alert" className="fu-field-error">{error}</p>}</div>
  const common = { id: name, name, value: Array.isArray(value) ? value.join(', ') : value, disabled: options.disabled === true, required: options.required === true, placeholder: options.placeholder, onChange: (event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => form?.setData(name, event.target.value), 'aria-invalid': error ? true : undefined, 'aria-describedby': error ? `${name}-error` : undefined }
  let input: React.ReactNode
  switch (node.kind) {
    case 'textarea': input = <textarea {...common} rows={options.rows ?? 4} />; break
    case 'select': case 'radio': case 'in':
      input = <select {...common} onChange={(event) => form?.setData(name, event.target.value)} multiple={options.multiple === true}><option value="">Select…</option>{(options.options ?? []).map((option: any) => <option key={String(option.value ?? option[0])} value={option.value ?? option[0]}>{option.label ?? option[1]}</option>)}</select>; break
    case 'checkbox': case 'boolean':
      input = <input id={name} name={name} type="checkbox" checked={Boolean(value)} onChange={(event) => form?.setData(name, event.target.checked)} disabled={common.disabled} />; break
    case 'password': input = <input {...common} type="password" autoComplete="new-password" />; break
    case 'date': input = <input {...common} type="date" />; break
    case 'datetime': input = <input {...common} type="datetime-local" />; break
    case 'time': input = <input {...common} type="time" />; break
    case 'number': case 'slider': input = <input {...common} type={node.kind === 'slider' ? 'range' : 'number'} min={options.min} max={options.max} step={options.step} />; break
    case 'upload': input = <input {...common} type="file" multiple={options.multiple === true} onChange={(event) => form?.setData(name, event.target.files)} />; break
    default: input = <input {...common} type="text" />
  }
  return <div className="fu-field"><label className="fu-field-label" htmlFor={name}>{labelOf(node)}{common.required ? ' *' : ''}</label>{input}{options.helperText && <p className="fu-field-description">{options.helperText}</p>}{error && <p id={`${name}-error`} role="alert" className="fu-field-error">{error}</p>}</div>
}
