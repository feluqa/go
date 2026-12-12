import React, { useContext } from 'react'
import { FormContext, PageContext, type WireNode } from '../contexts'

export function ActionRenderer({ node }: { node: WireNode }) {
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
  const error = node.name ? form?.errors[node.name] : undefined
  return <><button className="fu-button" type="button" disabled={form?.processing} onClick={onClick}>{label}</button>{error && <p role="alert">{error}</p>}</>
}
