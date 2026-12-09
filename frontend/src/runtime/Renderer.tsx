import React, { createContext, lazy, Suspense, useContext } from 'react'
import { useForm } from '@inertiajs/react'
import { resolveFeluqaFeature } from 'virtual:feluqa/features'
import { applyFeluqaEffects, inertiaFlash } from './effects'

type WireNode = { kind: string; name?: string; options?: Record<string, any>; meta?: Record<string, any> }
type RenderContext = { apiBase: string; data: Record<string, Record<string, any>>; errors: Record<string, string> }
export const explicitRendererKinds = [
  'action', 'actionGroup', 'boolean', 'chart:area', 'chart:bar', 'chart:line', 'checkbox', 'checkboxlist', 'colorpicker', 'date', 'daterange', 'datetime', 'displayAlert', 'displayDivider', 'displayHtml', 'displayImage', 'displayKeyValue', 'displayText', 'displayValue', 'flex', 'form', 'in', 'keyvalue', 'list', 'liveRegion', 'localeSwitcher', 'logo', 'media', 'mediaLibrary', 'navMenu', 'notifications', 'number', 'otp', 'password', 'radio', 'relation', 'repeater', 'richtext', 'row', 'section', 'select', 'slider', 'slug', 'spacer', 'stat', 'table', 'tabs', 'tags', 'text', 'textarea', 'themeToggle', 'time', 'togglebuttons', 'unsavedIndicator', 'upload', 'userMenu',
] as const
export const fallbackRendererKinds = ['displayRichtext'] as const

const PageContext = createContext<RenderContext>({ apiBase: '', data: {}, errors: {} })
type FormState = { name: string; data: Record<string, any>; errors: Record<string, string>; setData: (key: string, value: any) => void; submit: (url: string) => void; action: (url: string, name: string) => void; setError: (key: string, value: string) => void; reset: () => void; processing: boolean }
const FormContext = createContext<FormState | null>(null)

function TableUnavailable() {
  return <div className="fu-unsupported" role="note"><strong>Table feature is not enabled</strong><p>Enable the optional tables feature and install its peer dependencies.</p></div>
}

const LazyTable = lazy(async () => {
  const feature = await resolveFeluqaFeature('tables') as { TableRenderer?: React.ComponentType<any> } | null
  return { default: feature?.TableRenderer ?? TableUnavailable }
})

function MediaUnavailable() {
  return <div className="fu-unsupported" role="note"><strong>Media feature is not enabled</strong><p>Enable the media feature in the Feluqa Vite plugin.</p></div>
}

const LazyMediaLibrary = lazy(async () => {
  const feature = await resolveFeluqaFeature('media') as { MediaLibrary?: React.ComponentType<any> } | null
  return { default: feature?.MediaLibrary ?? MediaUnavailable }
})
const LazyUploadField = lazy(async () => {
  const feature = await resolveFeluqaFeature('media') as { UploadField?: React.ComponentType<any> } | null
  return { default: feature?.UploadField ?? MediaUnavailable }
})
function RichTextUnavailable() { return <div className="fu-unsupported" role="note"><strong>Rich text feature is not enabled</strong></div> }
const LazyRichText = lazy(async () => {
  const feature = await resolveFeluqaFeature('richtext') as { RichTextEditor?: React.ComponentType<any>; DisplayRichText?: React.ComponentType<any> } | null
  return { default: feature?.RichTextEditor ?? RichTextUnavailable }
})
const LazyDisplayRichText = lazy(async () => {
  const feature = await resolveFeluqaFeature('richtext') as { DisplayRichText?: React.ComponentType<any> } | null
  return { default: feature?.DisplayRichText ?? RichTextUnavailable }
})
function ChartsUnavailable() { return <div className="fu-unsupported" role="note"><strong>Charts feature is not enabled</strong></div> }
const LazyChart = lazy(async () => {
  const feature = await resolveFeluqaFeature('charts') as { Chart?: React.ComponentType<any> } | null
  return { default: feature?.Chart ?? ChartsUnavailable }
})

function labelOf(node: WireNode): string { return String(node.options?.label ?? node.name ?? '') }
function childrenOf(node: WireNode): WireNode[] { return Array.isArray(node.options?.children) ? node.options!.children : [] }

function Field({ node }: { node: WireNode }) {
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
    default: input = <input {...common} type={node.kind === 'text' || node.kind === 'slug' ? 'text' : 'text'} />
  }
  return <div className="fu-field"><label className="fu-field-label" htmlFor={name}>{labelOf(node)}{common.required ? ' *' : ''}</label>{input}{options.helperText && <p className="fu-field-description">{options.helperText}</p>}{error && <p id={`${name}-error`} role="alert" className="fu-field-error">{error}</p>}</div>
}

function FormNode({ node }: { node: WireNode }) {
  const page = useContext(PageContext)
  const name = node.name ?? String(node.options?.name ?? '')
  const form = useForm(page.data[name] ?? {})
  const value: FormState = {
    name,
    data: form.data as Record<string, any>,
    errors: form.errors as Record<string, string>,
    setData: (key, item) => form.setData(key, item),
    setError: (key, message) => form.setError(key, message),
    reset: () => form.reset(),
    submit: (url) => form.post(url, { onSuccess: (page) => applyFeluqaEffects(inertiaFlash(page), { name, reset: () => form.reset(), setData: (key, item) => form.setData(key, item) }) }),
    action: (url, actionName) => {
      void fetch(url, { method: 'POST', headers: { Accept: 'application/json', 'Content-Type': 'application/json', 'X-Requested-With': 'XMLHttpRequest' }, body: JSON.stringify({ payload: { form: form.data } }) })
        .then(async (response) => { const result = await response.json().catch(() => ({})); if (!response.ok) throw Object.assign(new Error(String(result.message ?? 'The action failed.')), { errors: result.errors }); applyFeluqaEffects(result.effects, { name, reset: () => form.reset(), setData: (key, item) => form.setData(key, item) }) })
        .catch((reason: any) => { if (reason.errors && typeof reason.errors === 'object') for (const [key, messages] of Object.entries(reason.errors)) form.setError(key, Array.isArray(messages) ? String(messages[0]) : String(messages)); else form.setError(actionName, reason instanceof Error ? reason.message : 'The action failed.') })
    },
    processing: form.processing,
  }
  return <FormContext.Provider value={value}><form className="fu-form" onSubmit={(event) => { event.preventDefault(); value.submit(`${page.apiBase}/forms/${encodeURIComponent(name)}`) }}>{childrenOf(node).map((child, index) => <NodeRenderer key={`${child.kind}-${child.name ?? index}`} node={child} />)}</form></FormContext.Provider>
}

function NodeRenderer({ node }: { node: WireNode }) {
  const options = node.options ?? {}
  const page = useContext(PageContext)
  switch (node.kind) {
    case 'form': return <FormNode node={node} />
    case 'text': case 'textarea': case 'password': case 'number': case 'date': case 'datetime': case 'time': case 'daterange': case 'radio': case 'checkboxlist': case 'togglebuttons': case 'in': case 'select': case 'slider': case 'otp': case 'upload': case 'media': case 'repeater': case 'relation': case 'slug': case 'boolean': case 'checkbox': case 'colorpicker': case 'keyvalue': case 'tags': case 'richtext': return <Field node={node} />
    case 'displayText': return <p>{options.content}</p>
    case 'displayHtml': return <div dangerouslySetInnerHTML={{ __html: String(options.html ?? '') }} />
    case 'displayAlert': return <div role="status" className={`fu-alert fu-alert-${options.variant ?? 'default'}`}>{options.title && <strong>{options.title}</strong>}<div>{options.description ?? options.content}</div></div>
    case 'displayDivider': return <hr className="fu-separator" />
    case 'displayImage': return <img src={String(options.src ?? '')} alt={String(options.alt ?? '')} />
    case 'displayKeyValue': return <dl>{(options.entries ?? []).map((entry: any, i: number) => <React.Fragment key={i}><dt>{entry.label}</dt><dd>{entry.value}</dd></React.Fragment>)}</dl>
    case 'displayValue': return <span>{String(options.value ?? '')}</span>
    case 'displayRichtext': return <Suspense fallback={<p role="status">Loading rich text…</p>}><LazyDisplayRichText state={options.state} /></Suspense>
    case 'mediaLibrary': return <Suspense fallback={<p role="status">Loading media…</p>}><LazyMediaLibrary node={node} apiBase={page.apiBase} /></Suspense>
    case 'table': return <Suspense fallback={<p role="status">Loading table…</p>}><LazyTable node={node} apiBase={page.apiBase} /></Suspense>
    case 'chart:bar': case 'chart:line': case 'chart:area': return <Suspense fallback={<p role="status">Loading chart…</p>}><LazyChart node={node} /></Suspense>
    case 'section': return <section className="fu-card"><header className="fu-card-header"><h2 className="fu-card-title">{options.heading ?? options.title}</h2>{options.description && <p>{options.description}</p>}</header><div className="fu-card-content">{childrenOf(node).map((child, i) => <NodeRenderer key={i} node={child} />)}</div></section>
    case 'flex': case 'row': case 'actionGroup': return <div className="fu-stack" data-kind={node.kind}>{childrenOf(node).map((child, i) => <NodeRenderer key={i} node={child} />)}</div>
    case 'tabs': return <div>{childrenOf(node).map((child, i) => <NodeRenderer key={i} node={child} />)}</div>
    case 'action': return <ActionNode node={node} />
    case 'stat': return <article className="fu-card"><strong>{options.label}</strong><div>{options.value}</div></article>
    case 'list': return <ul>{(options.items ?? []).map((item: any, i: number) => <li key={i}>{String(item.label ?? item)}</li>)}</ul>
    case 'spacer': return <div aria-hidden="true" style={{ minHeight: options.size ?? '1rem' }} />
    case 'logo': return <strong>{options.label ?? 'Feluqa'}</strong>
    case 'navMenu': return <nav aria-label="Panel navigation">{(options.items ?? []).map((item: any, i: number) => <a key={i} href={item.href}>{item.label}</a>)}</nav>
    case 'notifications': return <span aria-label="Notifications">Notifications</span>
    case 'themeToggle': return <button type="button" onClick={() => document.documentElement.classList.toggle('dark')}>Toggle theme</button>
    case 'userMenu': return <span>{options.label ?? 'Account'}</span>
    case 'localeSwitcher': return <span>{options.label ?? 'Language'}</span>
    case 'liveRegion': return <div aria-live="polite">{options.message}</div>
    case 'unsavedIndicator': return <span role="status">Unsaved changes</span>
    default: return <div className="fu-unsupported" role="note"><strong>Unsupported component: {node.kind}</strong><pre>{JSON.stringify(node.options ?? {}, null, 2)}</pre></div>
  }
}

function ActionNode({ node }: { node: WireNode }) {
  const form = useContext(FormContext)
  const page = useContext(PageContext)
  const spec = node.options?.spec ?? {}
  const label = node.options?.label ?? node.name ?? 'Submit'
  const href = spec.href
  const onClick = () => {
    if (spec.type === 'visit' && href) window.location.assign(href)
    else if (spec.type === 'submit' && form) form.submit(`${page.apiBase}/forms/${encodeURIComponent(String(spec.form ?? form.name))}`)
    else if (spec.type === 'server' && form) form.action(`${page.apiBase}/actions/${encodeURIComponent(node.name ?? '')}`, node.name ?? '')
  }
  return <button className="fu-button" type="button" disabled={form?.processing} onClick={onClick}>{label}</button>
}

export function StructureRenderer({ structure, data = {}, apiBase = '', errors = {} }: { structure: WireNode[]; data?: Record<string, Record<string, any>>; apiBase?: string; errors?: Record<string, string> }) {
  return <PageContext.Provider value={{ data, apiBase, errors }}><div className="fu-structure">{(structure ?? []).map((node, index) => <NodeRenderer key={`${node.kind}-${node.name ?? index}`} node={node} />)}</div></PageContext.Provider>
}
