import React from 'react'
import { StructureRenderer } from '@feluqa/frontend/runtime/Renderer'

type Props = { title?: string; subtitle?: string; slug?: string; structure?: any[]; data?: Record<string, Record<string, any>>; errors?: Record<string, string>; feluqa?: { apiBase?: string; brand?: string; nav?: any[] } }

export default function PanelPage(props: Props) {
  return <div className="fu-page"><header className="fu-page-header"><div><h1>{props.title}</h1>{props.subtitle && <p>{props.subtitle}</p>}</div></header><StructureRenderer structure={props.structure ?? []} data={props.data} errors={props.errors} apiBase={props.feluqa?.apiBase} /></div>
}
