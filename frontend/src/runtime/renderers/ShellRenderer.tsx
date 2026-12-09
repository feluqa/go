import React from 'react'
import type { WireNode } from '../contexts'

export function ShellRenderer({ node }: { node: WireNode }): React.ReactNode {
  const options = node.options ?? {}
  switch (node.kind) {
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
    default: return null
  }
}
