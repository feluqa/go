import React from 'react'
import { StructureRenderer } from '@feluqa/frontend/runtime/Renderer'

import type { PanelPageProps } from '@feluqa/frontend/runtime/contract'

export default function PanelPage(props: PanelPageProps) {
  return <div className="fu-page"><header className="fu-page-header"><div><h1>{props.title}</h1>{props.subtitle && <p>{props.subtitle}</p>}</div></header><StructureRenderer structure={props.structure} data={props.data} errors={props.errors} apiBase={props.feluqa?.apiBase} /></div>
}
