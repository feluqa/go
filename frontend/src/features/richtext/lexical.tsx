import React from 'react'

type LexNode = { type?: string; text?: string; tag?: string; url?: string; children?: LexNode[]; format?: number | string }
type LexState = { root?: LexNode }

export function isLexicalState(value: any): value is LexState { return Boolean(value && typeof value === 'object' && value.root && Array.isArray(value.root.children)) }

export function renderLexicalNode(node: LexNode, key: React.Key): React.ReactNode {
  const children = (node.children ?? []).map((child, index) => renderLexicalNode(child, index))
  switch (node.type) {
    case 'root': case 'paragraph': return <p key={key}>{children}</p>
    case 'text': {
      let content: React.ReactNode = node.text ?? ''
      if ((Number(node.format) & 1) !== 0) content = <strong>{content}</strong>
      if ((Number(node.format) & 2) !== 0) content = <em>{content}</em>
      if ((Number(node.format) & 4) !== 0) content = <s>{content}</s>
      if ((Number(node.format) & 8) !== 0) content = <u>{content}</u>
      return <React.Fragment key={key}>{content}</React.Fragment>
    }
    case 'heading': return node.tag === 'h1' ? <h1 key={key}>{children}</h1> : node.tag === 'h2' ? <h2 key={key}>{children}</h2> : <h3 key={key}>{children}</h3>
    case 'list': return node.tag === 'ol' ? <ol key={key}>{children}</ol> : <ul key={key}>{children}</ul>
    case 'listitem': return <li key={key}>{children}</li>
    case 'link': return <a key={key} href={safeHref(node.url)}>{children}</a>
    case 'linebreak': return <br key={key} />
    default: return <React.Fragment key={key}>{children}</React.Fragment>
  }
}

function safeHref(value?: string) {
  if (!value) return undefined
  try { const url = new URL(value, window.location.origin); return ['http:', 'https:', 'mailto:'].includes(url.protocol) ? value : undefined } catch { return undefined }
}

function textNode(text: string): LexNode { return { type: 'text', text, format: 0, detail: 0, mode: 'normal', style: '', version: 1 } as LexNode }
function elementNode(type: string, children: LexNode[], extra: Record<string, any> = {}): LexNode { return { type, children, direction: 'ltr', format: '', indent: 0, version: 1, ...extra } as unknown as LexNode }

function readInline(node: Node): LexNode[] {
  if (node.nodeType === Node.TEXT_NODE) return [textNode(node.textContent ?? '')]
  if (!(node instanceof HTMLElement)) return []
  const children = Array.from(node.childNodes).flatMap(readInline)
  switch (node.tagName) {
    case 'BR': return [{ type: 'linebreak', version: 1 } as LexNode]
    case 'STRONG': case 'B': return children.map((child) => ({ ...child, format: ((child as any).format ?? 0) | 1 }))
    case 'EM': case 'I': return children.map((child) => ({ ...child, format: ((child as any).format ?? 0) | 2 }))
    case 'S': case 'DEL': return children.map((child) => ({ ...child, format: ((child as any).format ?? 0) | 4 }))
    case 'U': return children.map((child) => ({ ...child, format: ((child as any).format ?? 0) | 8 }))
    case 'A': return [elementNode('link', children, { url: safeHref(node.getAttribute('href') ?? undefined) ?? '' })]
    default: return children
  }
}

export function serializeEditable(root: HTMLElement): LexState {
  const blocks: LexNode[] = []
  for (const element of Array.from(root.children)) {
    const children = Array.from(element.childNodes).flatMap(readInline)
    const tag = element.tagName.toLowerCase()
    if (tag === 'ul' || tag === 'ol') {
      const items = Array.from(element.children).map((item) => elementNode('listitem', Array.from(item.childNodes).flatMap(readInline), { value: 1 }))
      blocks.push(elementNode('list', items, { listType: tag === 'ol' ? 'number' : 'bullet', start: 1, tag }))
    } else if (/^h[1-3]$/.test(tag)) blocks.push(elementNode('heading', children, { tag }))
    else blocks.push(elementNode('paragraph', children))
  }
  if (!blocks.length) blocks.push(elementNode('paragraph', []))
  return { root: elementNode('root', blocks, { type: 'root' }) }
}
