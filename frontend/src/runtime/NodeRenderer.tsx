import React, { Suspense, useContext } from 'react'
import { useForm } from '@inertiajs/react'
import { applyFeluqaEffects, inertiaFlash } from './effects'
import { FieldRenderer } from './FieldRenderer'
import { FormContext, PageContext, childrenOf, type FormState, type WireNode } from './contexts'
import { LazyChart, LazyDisplayRichText, LazyMediaLibrary, LazyTable } from './lazyFeatures'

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

export function NodeRenderer({ node }: { node: WireNode }) {
  const options = node.options ?? {}
  const page = useContext(PageContext)
  switch (node.kind) {
    case 'form': return <FormNode node={node} />
    case 'text': case 'textarea': case 'password': case 'number': case 'date': case 'datetime': case 'time': case 'daterange': case 'radio': case 'checkboxlist': case 'togglebuttons': case 'in': case 'select': case 'slider': case 'otp': case 'upload': case 'media': case 'repeater': case 'relation': case 'slug': case 'boolean': case 'checkbox': case 'colorpicker': case 'keyvalue': case 'tags': case 'richtext': return <FieldRenderer node={node} />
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
