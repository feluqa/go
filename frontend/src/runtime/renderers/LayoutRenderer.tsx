import React from 'react'
import type { WireNode } from '../contexts'

export function LayoutRenderer({ node, renderChildren }: { node: WireNode; renderChildren: (node: WireNode) => React.ReactNode }): React.ReactNode {
  const options = node.options ?? {}
  switch (node.kind) {
    case 'section': return <section className="fu-card"><header className="fu-card-header"><h2 className="fu-card-title">{options.heading ?? options.title}</h2>{options.description && <p>{options.description}</p>}</header><div className="fu-card-content">{renderChildren(node)}</div></section>
    case 'flex': case 'row': case 'actionGroup': return <div className="fu-stack" data-kind={node.kind}>{renderChildren(node)}</div>
    case 'tabs': return <div>{renderChildren(node)}</div>
    default: return null
  }
}
