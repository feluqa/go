import React, { useRef } from 'react'
import { isLexicalState, renderLexicalNode, serializeEditable } from './lexical'

type Props = { name: string; value: any; options: Record<string, any>; onChange: (value: any) => void }
const empty = { root: { type: 'root', children: [{ type: 'paragraph', children: [], direction: null, format: '', indent: 0, version: 1 }], direction: null, format: '', indent: 0, version: 1 } }

export function RichTextEditor({ name, value, options, onChange }: Props) {
  const editor = useRef<HTMLDivElement>(null)
  const state = isLexicalState(value) ? value : empty
  function format(command: 'bold' | 'italic' | 'insertUnorderedList' | 'insertOrderedList') {
    editor.current?.focus()
    document.execCommand(command)
    if (editor.current) onChange(serializeEditable(editor.current))
  }
  return <div className="fu-richtext-editor">
    <div className="fu-richtext-toolbar" role="toolbar" aria-label={`${options.label ?? name} formatting`}>
      <button type="button" aria-label="Bold" onClick={() => format('bold')}><strong>B</strong></button>
      <button type="button" aria-label="Italic" onClick={() => format('italic')}><em>I</em></button>
      <button type="button" aria-label="Bullet list" onClick={() => format('insertUnorderedList')}>• List</button>
      <button type="button" aria-label="Numbered list" onClick={() => format('insertOrderedList')}>1. List</button>
    </div>
    <div id={name} ref={editor} className="fu-richtext-editable" role="textbox" aria-multiline="true" contentEditable suppressContentEditableWarning onInput={() => editor.current && onChange(serializeEditable(editor.current))} data-placeholder={options.placeholder ?? 'Write something…'}>
      {(state.root?.children ?? []).map((node: any, index: number) => renderLexicalNode(node, index))}
    </div>
  </div>
}
