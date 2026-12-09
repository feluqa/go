declare module 'virtual:feluqa/pages' {
  import type React from 'react'
  export function resolveFeluqaPage(name: string): Promise<React.ComponentType<Record<string, unknown>>>
}
