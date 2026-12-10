import React from 'react'
import type { WireNode } from '../contexts'

function gridStyle(columns: unknown): React.CSSProperties {
  const counts = typeof columns === 'number' ? { base: columns } : columns
  const style: Record<string, number> = {}
  if (counts && typeof counts === 'object') {
    for (const key of ['base', 'sm', 'md', 'lg', 'xl']) {
      const count = (counts as Record<string, unknown>)[key]
      if (typeof count === 'number' && Number.isInteger(count) && count >= 1 && count <= 8) {
        style[`--fu-cols-${key}`] = count
      }
    }
  }
  return style as React.CSSProperties
}

export function LayoutRenderer({ node, renderChildren }: { node: WireNode; renderChildren: (node: WireNode) => React.ReactNode }): React.ReactNode {
  const options = node.options ?? {}
  switch (node.kind) {
    case 'section': return <section className="fu-card"><header className="fu-card-header"><h2 className="fu-card-title">{options.heading ?? options.title}</h2>{options.description && <p>{options.description}</p>}</header><div className="fu-card-content">{renderChildren(node)}</div></section>
    case 'flex': case 'row': case 'actionGroup': return <div className="fu-stack" data-kind={node.kind}>{renderChildren(node)}</div>
    case 'stack':
    case 'grid': {
      const className = ['fu-stack', node.kind === 'grid' && 'fu-grid', options.class].filter(Boolean).join(' ')
      const gap = typeof options.gap === 'number' ? `${options.gap / 4}rem` : undefined
      const style = { ...(node.kind === 'grid' ? gridStyle(options.cols) : {}), gap }
      return <div className={className} style={style}>{renderChildren(node)}</div>
    }
    case 'aside':
      return <aside className={['fu-stack', options.class].filter(Boolean).join(' ')}>{renderChildren(node)}</aside>
    case 'collapsible':
      return <details className={options.class} open={!options.collapsed}><summary>{options.label}</summary><div className="fu-stack">{renderChildren(node)}</div></details>
    case 'tabs': return <div>{renderChildren(node)}</div>
    default: return null
  }
}
