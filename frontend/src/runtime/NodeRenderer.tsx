import React, { useContext } from 'react'
import { FieldRenderer } from './FieldRenderer'
import { childrenOf, PageContext, type WireNode } from './contexts'
import { ActionRenderer } from './renderers/ActionRenderer'
import { DisplayRenderer } from './renderers/DisplayRenderer'
import { FeatureRenderer } from './renderers/FeatureRenderer'
import { FormRenderer } from './renderers/FormRenderer'
import { LayoutRenderer } from './renderers/LayoutRenderer'
import { ShellRenderer } from './renderers/ShellRenderer'

const fieldKinds = new Set([
  'text', 'textarea', 'password', 'number', 'date', 'datetime', 'time', 'daterange',
  'radio', 'checkboxlist', 'togglebuttons', 'in', 'select', 'slider', 'otp', 'upload',
  'media', 'repeater', 'relation', 'slug', 'boolean', 'checkbox', 'colorpicker',
  'keyvalue', 'tags', 'richtext',
])
const displayKinds = new Set(['displayText', 'displayHtml', 'displayAlert', 'displayDivider', 'displayImage', 'displayKeyValue', 'displayValue'])
const featureKinds = new Set(['displayRichtext', 'mediaLibrary', 'table', 'chart:bar', 'chart:line', 'chart:area'])
const layoutKinds = new Set(['section', 'flex', 'row', 'actionGroup', 'tabs', 'stack', 'grid', 'aside', 'collapsible'])
const shellKinds = new Set(['stat', 'list', 'spacer', 'logo', 'navMenu', 'notifications', 'themeToggle', 'userMenu', 'localeSwitcher', 'liveRegion', 'unsavedIndicator'])

function renderFormChildren(node: WireNode): React.ReactNode {
  return childrenOf(node).map((child, index) => <NodeRenderer key={`${child.kind}-${child.name ?? index}`} node={child} />)
}

function renderLayoutChildren(node: WireNode): React.ReactNode {
  return childrenOf(node).map((child, index) => <NodeRenderer key={index} node={child} />)
}

export function NodeRenderer({ node }: { node: WireNode }) {
  const page = useContext(PageContext)
  if (node.kind === 'form') return <FormRenderer node={node} renderChildren={renderFormChildren} />
  if (fieldKinds.has(node.kind)) return <FieldRenderer node={node} />
  if (node.kind === 'action') return <ActionRenderer node={node} />
  if (displayKinds.has(node.kind)) return <DisplayRenderer node={node} />
  if (featureKinds.has(node.kind)) return <FeatureRenderer node={node} apiBase={page.apiBase} />
  if (layoutKinds.has(node.kind)) return <LayoutRenderer node={node} renderChildren={renderLayoutChildren} />
  if (shellKinds.has(node.kind)) return <ShellRenderer node={node} />

  return <div className="fu-unsupported" role="note"><strong>Unsupported component: {node.kind}</strong><pre>{JSON.stringify(node.options ?? {}, null, 2)}</pre></div>
}
