import React, { useContext, useRef } from 'react'
import { matches, readPath } from '../conditions'
import { FormContext, FormScopeContext, type WireNode } from '../contexts'
import { nodeIdentity, type FormData } from '../contract'

export function RepeaterRenderer({ node, disabled, renderChild }: {
  node: WireNode
  disabled?: boolean
  renderChild: (child: WireNode) => React.ReactNode
}) {
  const form = useContext(FormContext)
  const parent = useContext(FormScopeContext)
  const identity = useRef({ next: 0, keys: [] as number[] })
  if (!form || !node.name) return null
  const root = form.data
  const scope = parent?.data ?? root
  const path = parent ? `${parent.path}.${node.name}` : node.name
  const fieldPath = parent ? `${parent.fieldPath}.${node.name}` : node.name
  const raw = readPath(root, path)
  const rows: FormData[] = Array.isArray(raw) ? raw : []
  const fields: WireNode[] = Array.isArray(node.options?.fields) ? node.options.fields : []
  const ids = identity.current
  while (ids.keys.length < rows.length) ids.keys.push(ids.next++)
  if (ids.keys.length > rows.length) ids.keys.length = rows.length
  const min = Number(node.options?.minItems ?? 0)
  const max = Number(node.options?.maxItems ?? Infinity)
  const change = (nextRows: FormData[], nextKeys: number[]) => {
    ids.keys = nextKeys
    form.setData(path, nextRows)
  }
  const move = (i: number, j: number) => {
    const nextRows = [...rows], nextKeys = [...ids.keys]
    ;[nextRows[i], nextRows[j]] = [nextRows[j], nextRows[i]]
    ;[nextKeys[i], nextKeys[j]] = [nextKeys[j], nextKeys[i]]
    change(nextRows, nextKeys)
  }
  const error = form.errors[path]
  return <fieldset disabled={disabled || form.processing} className="fu-repeater">
    <legend>{node.options?.label ?? node.name}{matches(node.meta?.requiredIf, scope, root) || node.options?.required ? ' *' : ''}</legend>
    {rows.map((row, i) => <FormScopeContext.Provider value={{ data: row, path: `${path}.${i}`, fieldPath }} key={ids.keys[i]}>
      <fieldset>
        <legend>Item {i + 1}</legend>
        {fields.map((field, index) => <React.Fragment key={nodeIdentity(field, index)}>{renderChild(field)}</React.Fragment>)}
        <button type="button" disabled={i === 0} onClick={() => move(i, i - 1)}>Move up</button>
        <button type="button" disabled={i === rows.length - 1} onClick={() => move(i, i + 1)}>Move down</button>
        <button type="button" disabled={rows.length <= min} onClick={() => change(rows.filter((_, index) => index !== i), ids.keys.filter((_, index) => index !== i))}>Remove item</button>
      </fieldset>
    </FormScopeContext.Provider>)}
    <button type="button" disabled={rows.length >= max} onClick={() => change([...rows, {}], [...ids.keys, ids.next++])}>Add item</button>
    {error && <p role="alert" data-invalid-field={path}>{error}</p>}
  </fieldset>
}
