import React from 'react'
import type { WireNode } from '../contexts'

export function DisplayRenderer({ node }: { node: WireNode }): React.ReactNode {
  const options = node.options ?? {}
  switch (node.kind) {
    case 'displayText': return <p>{options.content}</p>
    case 'displayHtml': return <div dangerouslySetInnerHTML={{ __html: String(options.html ?? '') }} />
    case 'displayAlert': return <div role="status" className={`fu-alert fu-alert-${options.variant ?? 'default'}`}>{options.title && <strong>{options.title}</strong>}<div>{options.description ?? options.content}</div></div>
    case 'displayDivider': return <hr className="fu-separator" />
    case 'displayImage': return <img src={String(options.src ?? '')} alt={String(options.alt ?? '')} />
    case 'displayKeyValue': return <dl>{(options.entries ?? []).map((entry: any, i: number) => <React.Fragment key={i}><dt>{entry.label}</dt><dd>{entry.value}</dd></React.Fragment>)}</dl>
    case 'displayValue': return <span>{String(options.value ?? '')}</span>
    default: return null
  }
}
