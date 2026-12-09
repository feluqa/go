import React, { Suspense } from 'react'
import { LazyChart, LazyDisplayRichText, LazyMediaLibrary, LazyTable } from '../lazyFeatures'
import type { WireNode } from '../contexts'

export function FeatureRenderer({ node, apiBase }: { node: WireNode; apiBase: string }): React.ReactNode {
  const options = node.options ?? {}
  switch (node.kind) {
    case 'displayRichtext': return <Suspense fallback={<p role="status">Loading rich text…</p>}><LazyDisplayRichText state={options.state} /></Suspense>
    case 'mediaLibrary': return <Suspense fallback={<p role="status">Loading media…</p>}><LazyMediaLibrary node={node} apiBase={apiBase} /></Suspense>
    case 'table': return <Suspense fallback={<p role="status">Loading table…</p>}><LazyTable node={node} apiBase={apiBase} /></Suspense>
    case 'chart:bar': case 'chart:line': case 'chart:area': return <Suspense fallback={<p role="status">Loading chart…</p>}><LazyChart node={node} /></Suspense>
    default: return null
  }
}
