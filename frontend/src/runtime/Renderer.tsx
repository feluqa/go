import React from 'react'
import { NodeRenderer } from './NodeRenderer'
import { PageContext, type WireNode } from './contexts'

export const explicitRendererKinds = [
  'action', 'actionGroup', 'aside', 'boolean', 'chart:area', 'chart:bar', 'chart:line', 'checkbox', 'checkboxlist', 'collapsible', 'colorpicker', 'date', 'daterange', 'datetime', 'displayAlert', 'displayDivider', 'displayHtml', 'displayImage', 'displayKeyValue', 'displayText', 'displayValue', 'flex', 'form', 'grid', 'in', 'keyvalue', 'list', 'liveRegion', 'localeSwitcher', 'logo', 'media', 'mediaLibrary', 'navMenu', 'notifications', 'number', 'otp', 'password', 'radio', 'relation', 'repeater', 'richtext', 'row', 'section', 'select', 'slider', 'slug', 'spacer', 'stack', 'stat', 'table', 'tabs', 'tags', 'text', 'textarea', 'themeToggle', 'time', 'togglebuttons', 'unsavedIndicator', 'upload', 'userMenu',
] as const

export const fallbackRendererKinds = ['displayRichtext'] as const

export function StructureRenderer({ structure, data = {}, apiBase = '', errors = {} }: { structure: WireNode[]; data?: Record<string, Record<string, any>>; apiBase?: string; errors?: Record<string, string> }) {
  return <PageContext.Provider value={{ data, apiBase, errors }}><div className="fu-structure">{(structure ?? []).map((node, index) => <NodeRenderer key={`${node.kind}-${node.name ?? index}`} node={node} />)}</div></PageContext.Provider>
}
