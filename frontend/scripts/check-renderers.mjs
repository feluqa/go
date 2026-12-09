import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = resolve(fileURLToPath(new URL('../..', import.meta.url)))
const kinds = JSON.parse(readFileSync(resolve(root, 'internal/e2e/testdata/contracts/renderer-types.json'), 'utf8'))
const source = readFileSync(resolve(root, 'frontend/src/runtime/Renderer.tsx'), 'utf8')
const list = (name) => {
  const match = source.match(new RegExp(`export const ${name} = \\[([\\s\\S]*?)\\] as const`))
  if (!match) throw new Error(`Renderer.tsx has no ${name} registry`)
  return [...match[1].matchAll(/'([^']+)'/g)].map((item) => item[1])
}
const explicit = new Set(list('explicitRendererKinds'))
const fallback = new Set(list('fallbackRendererKinds'))
const missing = kinds.filter((kind) => !explicit.has(kind) && !fallback.has(kind))
if (missing.length) throw new Error(`Missing React renderers for Go wire kinds: ${missing.join(', ')}`)
console.log(`Renderer coverage passed for ${kinds.length} Go wire kinds (${fallback.size} visible fallbacks).`)
