import React, { useContext } from 'react'
import { useForm } from '@inertiajs/react'
import { applyFeluqaEffects, inertiaFlash } from '../effects'
import { FormContext, PageContext, type FormState, type WireNode } from '../contexts'

export function FormRenderer({ node, renderChildren }: { node: WireNode; renderChildren: (node: WireNode) => React.ReactNode }) {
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
  return <FormContext.Provider value={value}><form className="fu-form" onSubmit={(event) => { event.preventDefault(); value.submit(`${page.apiBase}/forms/${encodeURIComponent(name)}`) }}>{renderChildren(node)}</form></FormContext.Provider>
}
