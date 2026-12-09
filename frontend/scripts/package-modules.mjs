import { cp, mkdir, readdir, rm } from 'node:fs/promises'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const scripts = dirname(fileURLToPath(import.meta.url))
const frontend = resolve(scripts, '..')
const repository = resolve(frontend, '..')
const modules = join(repository, 'modules')
const output = join(frontend, 'dist/modules')

await rm(output, { recursive: true, force: true })
await mkdir(output, { recursive: true })
for (const entry of await readdir(modules, { withFileTypes: true })) {
  if (!entry.isDirectory()) continue
  const source = join(modules, entry.name, 'frontend')
  try {
    await cp(source, join(output, entry.name, 'frontend'), { recursive: true, force: true })
  } catch (error) {
    if (error?.code !== 'ENOENT') throw error
  }
}
