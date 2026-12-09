import React from 'react'
import { isLexicalState, renderLexicalNode } from './lexical'

export function DisplayRichText({ state }: { state?: any }) {
  if (!isLexicalState(state)) return null
  return <div className="fu-richtext-display">{(state.root?.children ?? []).map((node: any, index: number) => renderLexicalNode(node, index))}</div>
}
