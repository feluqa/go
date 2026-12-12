import React, { Suspense, useContext } from 'react'
import { FormContext, FormScopeContext, PageContext, labelOf, type WireNode } from './contexts'
import { matches, readPath } from './conditions'
import { SelectOptions } from './SelectOptions'
import { LazyMediaLibrary, LazyRichText, LazyUploadField } from './lazyFeatures'

export function FieldRenderer({ node, disabled }: { node: WireNode; disabled?: boolean }) {
  const form = useContext(FormContext)
  const page = useContext(PageContext)
  const scope = useContext(FormScopeContext)
  const fieldName = node.name ?? ''
  const name = scope ? `${scope.path}.${fieldName}` : fieldName
  const fieldPath = scope ? `${scope.fieldPath}.${fieldName}` : fieldName
  const options = node.options ?? {}
  const root = form?.data ?? {}
  const state = scope?.data ?? root
  const value = readPath(root, name) ?? options.value ?? ''
  const error = form?.errors[name] ?? page.errors[name]
  const locked = disabled || options.disabled === true
  const required = !locked && (options.required === true || matches(node.meta?.requiredIf, state, root))
  const set = (item: unknown) => { if (!locked) form?.setData(name, item) }
  if (node.kind === 'upload') return <fieldset disabled={locked}><div className="fu-field"><label className="fu-field-label" htmlFor={name}>{labelOf(node)}{required ? ' *' : ''}</label><Suspense fallback={<p role="status">Loading upload…</p>}><LazyUploadField node={node} name={name} options={options} apiBase={page.apiBase} value={value} onChange={(next: any) => set(next)} /></Suspense>{error && <p role="alert" className="fu-field-error">{error}</p>}</div></fieldset>
  if (node.kind === 'media') return <fieldset disabled={locked}><div className="fu-field"><label className="fu-field-label" htmlFor={name}>{labelOf(node)}{required ? ' *' : ''}</label><Suspense fallback={<p role="status">Loading media…</p>}><LazyMediaLibrary node={node} apiBase={page.apiBase} value={value} onChange={(next: any) => set(next)} /></Suspense>{error && <p role="alert" className="fu-field-error">{error}</p>}</div></fieldset>
  if (node.kind === 'richtext') return <fieldset disabled={locked}><div className="fu-field"><label className="fu-field-label" htmlFor={name}>{labelOf(node)}{required ? ' *' : ''}</label><Suspense fallback={<p role="status">Loading editor…</p>}><LazyRichText name={name} value={value} options={options} onChange={(next: any) => set(next)} /></Suspense>{error && <p role="alert" className="fu-field-error">{error}</p>}</div></fieldset>
  const common = { id: name, name, value: Array.isArray(value) ? value.join(', ') : value, disabled: locked, required, placeholder: options.placeholder, onChange: (event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => set(event.target.value), 'aria-invalid': error ? true : undefined, 'aria-describedby': error ? `${name}-error` : undefined }
  let input: React.ReactNode
  switch (node.kind) {
    case 'textarea': input = <textarea {...common} rows={options.rows ?? 4} />; break
    case 'select': case 'radio': case 'in':
      {
        const multiple = options.multiple === true
        const choices = (options.options ?? []).map((option: any) => ({ value: option.value ?? option[0], label: option.label ?? option[1] }))
        const { onChange: _onChange, ...rest } = common
        const attributes = { ...rest, value: multiple ? (Array.isArray(value) ? value.map(String) : []) : String(value) }
        input = node.kind === 'select' && options.async && form
          ? <SelectOptions attributes={attributes} apiBase={page.apiBase} fieldPath={fieldPath} state={state} dependencies={options.dependsOn ?? []} initial={choices} multiple={multiple} onValue={set} />
          : <select {...attributes} multiple={multiple} onChange={(event) => set(multiple ? Array.from(event.target.selectedOptions, (option) => option.value) : event.target.value)}>{!multiple && <option value="">Select</option>}{choices.map((option: { value: string; label: string }) => <option key={option.value} value={option.value}>{option.label}</option>)}</select>
        break
      }
    case 'checkbox': case 'boolean':
      input = <input id={name} name={name} type="checkbox" checked={Boolean(value)} onChange={(event) => set(event.target.checked)} disabled={locked} required={required} aria-invalid={common["aria-invalid"]} aria-describedby={common["aria-describedby"]} />; break
    case 'password': input = <input {...common} type="password" autoComplete="new-password" />; break
    case 'date': input = <input {...common} type="date" />; break
    case 'datetime': input = <input {...common} type="datetime-local" />; break
    case 'time': input = <input {...common} type="time" />; break
    case 'number': case 'slider': input = <input {...common} type={node.kind === 'slider' ? 'range' : 'number'} min={options.min} max={options.max} step={options.step}
      onChange={(event) => set(Number.isFinite(event.target.valueAsNumber) ? event.target.valueAsNumber : '')} />; break
    case 'upload': input = <input {...common} type="file" multiple={options.multiple === true} onChange={(event) => form?.setData(name, event.target.files)} />; break
    default: input = <input {...common} type="text" />
  }
  return <div className="fu-field"><label className="fu-field-label" htmlFor={name}>{labelOf(node)}{common.required ? ' *' : ''}</label>{input}{options.helperText && <p className="fu-field-description">{options.helperText}</p>}{error && <p id={`${name}-error`} role="alert" className="fu-field-error">{error}</p>}</div>
}
