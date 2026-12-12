import React, { useContext, useEffect, useRef, useState } from 'react'
import { useForm } from '@inertiajs/react'
import { applyFeluqaEffects, inertiaFlash } from '../effects'
import { FormContext, PageContext, type FormState, type WireNode } from '../contexts'
import type { JSONFormErrors } from '../contract'
import { postJSON } from '../jsonRequest'

export function FormRenderer({ node, renderChildren }: { node: WireNode; renderChildren: (node: WireNode) => React.ReactNode }) {
  const page = useContext(PageContext)
  const name = node.name ?? String(node.options?.name ?? '')
  const form = useForm(page.data[name] ?? {})
  const latest = useRef(form)
  latest.current = form
  const wrapper = useRef<HTMLFormElement>(null)
  const revision = useRef(0)
  const order = useRef<Promise<void>>(Promise.resolve())
  const lifetime = useRef<AbortController | null>(null)
  const [pending, setPending] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    lifetime.current = controller
    return () => { controller.abort(); latest.current.cancel() }
  }, [])

  const enqueue = (operation: (signal: AbortSignal) => Promise<void>) => {
    const signal = lifetime.current?.signal
    if (!signal || signal.aborted) return
    setPending((count) => count + 1)
    order.current = order.current.then(async () => {
      if (!signal.aborted) await operation(signal)
    }).catch(() => {
      if (!signal.aborted) latest.current.setError('_form', 'Unable to complete the request.')
    }).finally(() => {
      if (!signal.aborted) setPending((count) => count - 1)
    })
  }
  const setData = (key: string, item: any) => {
    revision.current++
    latest.current.setData(key, item)
  }
  const reset = () => {
    revision.current++
    latest.current.reset()
  }
  const effects = (payload: unknown, current: number) => {
    const stillCurrent = revision.current === current
    applyFeluqaEffects(payload, {
      name,
      reset: () => { if (stillCurrent) reset() },
      setData: (key, value) => { if (stillCurrent) setData(key, value) },
    })
  }
  const focusError = (keys: string[]) => {
    requestAnimationFrame(() => {
      const field = Array.from(wrapper.current?.elements ?? []).find(
        (item): item is HTMLElement => item instanceof HTMLElement && keys.includes(item.getAttribute('name') ?? ''),
      )
      field?.focus()
    })
  }
  const value: FormState = {
    name,
    data: form.data,
    errors: form.errors,
    setData,
    setError: (key, message) => latest.current.setError(key, message),
    reset,
    submit: (url) => enqueue((signal) => new Promise((done) => {
      const current = revision.current
      latest.current.clearErrors()
      latest.current.post(url, {
        onSuccess: (result) => { if (!signal.aborted) effects(inertiaFlash(result), current) },
        onError: (errors) => {
          if (signal.aborted) return
          if (current === revision.current) focusError(Object.keys(errors))
          else latest.current.clearErrors()
        },
        onFinish: () => done(),
      })
    })),
    action: (url, actionName) => enqueue(async (signal) => {
      const current = revision.current
      latest.current.clearErrors()
      const response = await postJSON(url, { payload: { form: latest.current.data } }, signal)
      const result = await response.json().catch(() => ({})) as { message?: string; errors?: JSONFormErrors; effects?: unknown }
      if (signal.aborted) return
      if (response.ok) {
        effects(result.effects, current)
        return
      }
      if (current !== revision.current) return
      if (result.errors) {
        for (const [key, errors] of Object.entries(result.errors)) latest.current.setError(key, errors[0] ?? 'Invalid value.')
        focusError(Object.keys(result.errors))
      } else {
        latest.current.setError(actionName, result.message ?? 'The action failed.')
      }
    }),
    processing: pending > 0 || form.processing,
  }
  return <FormContext.Provider value={value}>
    <form ref={wrapper} className="fu-form" onSubmit={(event) => {
      event.preventDefault()
      if (!value.processing) value.submit(`${page.apiBase}/forms/${encodeURIComponent(name)}`)
    }}>
      {renderChildren(node)}
      {value.errors._form && <p role="alert">{value.errors._form}</p>}
    </form>
  </FormContext.Provider>
}
