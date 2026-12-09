export type SerializedField = {
  kind: string
  name?: string
  options?: Record<string, unknown>
  meta?: Record<string, unknown>
}

export type SerializedSchema = {
  kind: string
  name?: string
  options?: Record<string, unknown> & { children?: SerializedField[]; name?: string }
  meta?: Record<string, unknown>
}

export type FlowProps = {
  flow: { id: string; title: string; description?: string; action: string; method: 'post' }
  schema: SerializedSchema
  links: { flow: string; href: string; label: string }[]
  status?: string
  verify?: { channel: 'sms' | 'email' | 'whatsapp'; target: string; resendIn: number }
  errors: Record<string, string>
}
