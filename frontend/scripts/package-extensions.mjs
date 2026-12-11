import { access, cp, mkdir, mkdtemp, rename, rm, writeFile } from 'node:fs/promises'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { inertiaContractVersion, readSources } from '../dist/vite/sources.js'

const frontend = fileURLToPath(new URL('..', import.meta.url))
const input = resolve(process.env.FELUQA_FRONTEND_SOURCES || join(frontend, 'sources.json'))
const extensions = readSources(input)
const required = {
  auth: ['pages/Login.tsx', 'pages/FlowPage.tsx'],
  forms: ['features/dates/index.tsx', 'features/richtext/index.tsx'],
  media: ['features/media/index.tsx'],
  panel: ['pages/Page.tsx', 'pages/ErrorPage.tsx'],
  tables: ['features/tables/index.tsx'],
  widgets: ['features/charts/index.tsx'],
}
for (const [id, files] of Object.entries(required)) {
  const source = extensions.find((extension) => extension.id === id)
  if (!source) throw new Error(`${input}: required Feluqa release source "${id}" is missing`)
  for (const file of files) {
    try {
      await access(join(source.root, file))
    } catch (cause) {
      throw new Error(`${input}: "${id}" is missing required release file "${file}"`, { cause })
    }
  }
}
const dist = join(frontend, 'dist')
const output = join(dist, 'packages')
await mkdir(dist, { recursive: true })
const staging = await mkdtemp(join(dist, 'package-sources-'))
try {
  const packaged = []
  for (const { id, root } of extensions) {
    const relative = `${id}/frontend`
    const destination = join(staging, relative)
    await mkdir(dirname(destination), { recursive: true })
    await cp(root, destination, {
      recursive: true,
      filter: (path) => !['.git', 'node_modules', 'dist'].includes(path.split(/[/\\\\]/).at(-1)) &&
        !path.endsWith('.go'),
    })
    packaged.push({ id, root: relative })
  }
  await writeFile(join(staging, 'sources.json'), JSON.stringify({ inertiaContract: inertiaContractVersion, extensions: packaged }, null, 2) + '\n')
  await rm(output, { recursive: true, force: true })
  await rename(staging, output)
} finally {
  await rm(staging, { recursive: true, force: true })
}
