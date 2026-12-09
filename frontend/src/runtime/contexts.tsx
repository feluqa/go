import { createContext } from 'react'

export type WireNode = { kind: string; name?: string; options?: Record<string, any>; meta?: Record<string, any> }
export type RenderContext = { apiBase: string; data: Record<string, Record<string, any>>; errors: Record<string, string> }
export type FormState = {
  name: string
  data: Record<string, any>
  errors: Record<string, string>
  setData: (key: string, value: any) => void
  submit: (url: string) => void
  action: (url: string, name: string) => void
  setError: (key: string, value: string) => void
  reset: () => void
  processing: boolean
}

export const PageContext = createContext<RenderContext>({ apiBase: '', data: {}, errors: {} })
export const FormContext = createContext<FormState | null>(null)

export function labelOf(node: WireNode): string {
  return String(node.options?.label ?? node.name ?? '')
}

export function childrenOf(node: WireNode): WireNode[] {
  return Array.isArray(node.options?.children) ? node.options.children : []
}
