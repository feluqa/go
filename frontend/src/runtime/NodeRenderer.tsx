import React, { useContext } from 'react'
import { FieldRenderer } from './FieldRenderer'
import { childrenOf, FormContext, FormScopeContext, PageContext, type WireNode } from './contexts'
import { matches } from './conditions'
import { nodeIdentity } from './contract'
import { RepeaterRenderer } from './renderers/RepeaterRenderer'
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
  return childrenOf(node).map((child, index) => <NodeRenderer key={nodeIdentity(child, index)} node={child} />)
}

function renderLayoutChildren(node: WireNode): React.ReactNode {
  return childrenOf(node).map((child, index) => <NodeRenderer key={nodeIdentity(child, index)} node={child} />)
}

export function NodeRenderer({ node }: { node: WireNode }) {
  const page = useContext(PageContext)
  const form = useContext(FormContext)
  const scope = useContext(FormScopeContext)
  const root = form?.data ?? {}
  const state = scope?.data ?? root
  if (node.meta?.hidden || matches(node.meta?.hiddenIf, state, root)) return null
  const disabled = node.meta?.disabled || matches(node.meta?.disabledIf, state, root)
  if (node.kind === 'repeater') return <RepeaterRenderer node={node} disabled={disabled} renderChild={(child) => <NodeRenderer node={child} />} />
  if (node.kind === 'form') return <FormRenderer node={node} renderChildren={renderFormChildren} />
  if (fieldKinds.has(node.kind)) return <FieldRenderer node={node} disabled={disabled} />
  if (node.kind === 'action') return <ActionRenderer node={node} />
  if (displayKinds.has(node.kind)) return <DisplayRenderer node={node} />
  if (featureKinds.has(node.kind)) return <FeatureRenderer node={node} apiBase={page.apiBase} />
  if (layoutKinds.has(node.kind)) {
    const layout = <LayoutRenderer node={node} renderChildren={renderLayoutChildren} />
    return disabled ? <fieldset disabled>{layout}</fieldset> : layout
  }
  if (shellKinds.has(node.kind)) return <ShellRenderer node={node} />

  return <div className="fu-unsupported" role="note"><strong>Unsupported component: {node.kind}</strong><pre>{JSON.stringify(node.options ?? {}, null, 2)}</pre></div>
}
