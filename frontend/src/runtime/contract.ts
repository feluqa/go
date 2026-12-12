import type { Condition } from './conditions'

export type WireNode = {
  kind: string
  name?: string
  options?: Record<string, any>
  meta?: {
    [key: string]: unknown
    id?: string
    hidden?: boolean
    disabled?: boolean
    hiddenIf?: Condition
    disabledIf?: Condition
    requiredIf?: Condition
    omitIf?: Condition
  }
}

export type FormData = Record<string, any>
export type FormErrors = Record<string, string>
export type JSONFormErrors = Record<string, string[]>

export type PanelPageProps = {
  title?: string
  subtitle?: string
  slug?: string
  structure?: WireNode
  data?: Record<string, FormData>
  errors?: FormErrors
  feluqa?: { apiBase?: string; brand?: string | null; nav?: unknown[] }
}

export type Choice = { value: string | number; label: string }
export type SelectOptionsResponse = { options: Choice[] }

export function nodeIdentity(node: WireNode, index: number) {
  return node.meta?.id ?? `${node.kind}:${node.name ?? index}`
}
