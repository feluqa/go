import React, { useEffect, useMemo, useRef } from 'react'
import { useForm } from '@inertiajs/react'
import { Button } from '@feluqa/frontend/ui/primitives/button'
import { Input } from '@feluqa/frontend/ui/primitives/input'
import { Label } from '@feluqa/frontend/ui/primitives/label'
import { PasswordInput } from '@feluqa/frontend/ui/composites/password-input'
import type { FlowProps, SerializedField } from './types'
import { authText } from './messages'

type Choice = { value: string; label: string }
type FormValues = Record<string, string | boolean | number | null>

function fieldOptions(field: SerializedField): Record<string, any> {
  return field.options ?? {}
}

function choicesOf(options: Record<string, any>): Choice[] {
  const choices = options.options ?? options.choices ?? []
  if (!Array.isArray(choices)) return []
  return choices.map((choice: any) => {
    if (Array.isArray(choice)) return { value: String(choice[0] ?? ''), label: String(choice[1] ?? choice[0] ?? '') }
    if (choice && typeof choice === 'object') return { value: String(choice.value ?? choice.key ?? ''), label: String(choice.label ?? choice.name ?? choice.value ?? '') }
    return { value: String(choice), label: String(choice) }
  })
}

function initialValues(fields: SerializedField[]): FormValues {
  const values: FormValues = {}
  for (const field of fields) {
    if (!field.name) continue
    const options = fieldOptions(field)
    values[field.name] = options.value ?? (field.kind === 'checkbox' ? false : '')
  }
  return values
}

function fieldType(kind: string): string {
  if (kind === 'email' || kind === 'password' || kind === 'tel') return kind
  return 'text'
}

export function SchemaForm({ flow, schema, status, errors: serverErrors = {} }: FlowProps) {
  const fields = schema.options?.children ?? []
  const initial = useMemo(() => initialValues(fields), [fields])
  const form = useForm<FormValues>(initial)
  const formRef = useRef<HTMLFormElement>(null)
  const errors = { ...serverErrors, ...form.errors } as Record<string, string>
  const errorKey = Object.keys(errors).sort().join(',')
  const language = typeof document === 'undefined' ? 'en' : document.documentElement.lang

  useEffect(() => {
    if (!errorKey || !formRef.current) return
    requestAnimationFrame(() => formRef.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus())
  }, [errorKey])

  const submit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    form.post(flow.action, {
      preserveScroll: true,
      onError: () => requestAnimationFrame(() => formRef.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()),
    })
  }

  return <form ref={formRef} onSubmit={submit} noValidate className="grid gap-5">
    {status && <p role="status" aria-live="polite" className="text-sm text-foreground">{status}</p>}
    {Object.keys(errors).length > 0 && <div role="alert" aria-live="polite" className="rounded-md border border-destructive/40 bg-destructive/5 p-3 text-sm">
      <p className="font-medium">{authText('errors', language)}</p>
      <ul className="mt-1 list-inside list-disc">{Object.entries(errors).map(([name, message]) => <li key={name}>{message}</li>)}</ul>
    </div>}
    <div className="grid gap-4">
      {fields.map((field, index) => {
        const name = field.name ?? `field-${index}`
        const options = fieldOptions(field)
        const label = String(options.label ?? field.name ?? '')
        const error = errors[name]
        const descriptionId = `${name}-description`
        const errorId = `${name}-error`
        const describedBy = [options.description ? descriptionId : '', error ? errorId : ''].filter(Boolean).join(' ') || undefined
        const common = {
          id: name,
          name,
          disabled: options.disabled === true || form.processing,
          required: options.required === true,
          autoComplete: options.autocomplete ? String(options.autocomplete) : undefined,
          placeholder: options.placeholder ? String(options.placeholder) : undefined,
          'aria-invalid': error ? true : undefined,
          'aria-describedby': describedBy,
        }
        const value = form.data[name]
        let control: React.ReactNode
        if (field.kind === 'checkbox') {
          control = <label className="flex items-center gap-2">
            <input {...common} type="checkbox" checked={Boolean(value)} onChange={(event) => form.setData(name, event.target.checked)} className="size-4 rounded border-input accent-primary" />
            <span>{label}</span>
          </label>
        } else if (field.kind === 'select') {
          control = <select {...common} value={String(value ?? '')} onChange={(event) => form.setData(name, event.target.value)} className="h-9 w-full rounded-md border border-input bg-background px-3 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring">
            <option value="">{String(options.placeholder ?? '')}</option>
            {choicesOf(options).map((choice) => <option key={choice.value} value={choice.value}>{choice.label}</option>)}
          </select>
        } else if (field.kind === 'password') {
          control = <PasswordInput {...common} value={String(value ?? '')} onChange={(event) => form.setData(name, event.target.value)} />
        } else {
          control = <Input {...common} type={fieldType(field.kind)} value={String(value ?? '')} onChange={(event) => form.setData(name, event.target.value)} />
        }

        return <div key={`${field.kind}-${name}`} className="grid gap-2">
          {field.kind !== 'checkbox' && <Label htmlFor={name}>{label}{common.required && <span aria-hidden="true"> *</span>}</Label>}
          {control}
          {options.description && <p id={descriptionId} className="text-sm text-muted-foreground">{String(options.description)}</p>}
          {error && <p id={errorId} className="text-sm text-destructive">{error}</p>}
        </div>
      })}
    </div>
    <Button type="submit" disabled={form.processing} className="w-full">
      {form.processing ? authText('processing', language) : flow.title || authText('submit', language)}
    </Button>
  </form>
}
