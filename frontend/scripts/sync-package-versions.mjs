import { readdir, readFile, writeFile } from 'node:fs/promises'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const repositoryRoot = resolve(frontendRoot, '..')
const version = process.argv[2]
if (!version) throw new Error('Usage: node sync-package-versions.mjs <version>')
const ignored = new Set(['.git', 'node_modules', 'vendor', 'dist', '.cache', '.tmp'])

async function syncManifest(manifest, inheritedOwner = false) {
  try {
    const pkg = JSON.parse(await readFile(manifest, 'utf8'))
    const id = pkg.feluqa?.id
    if (id && inheritedOwner) {
      throw new Error(manifest + ': nested Go subpackages inherit owner metadata; remove this package.json catalog entry')
    }
    if (id) {
      pkg.version = version
      await writeFile(manifest, JSON.stringify(pkg, null, 2) + '\n')
    }
    return Boolean(id)
  } catch (error) {
    if (error?.code !== 'ENOENT' && !(error instanceof SyntaxError)) throw error
    return inheritedOwner
  }
}

async function walk(directory, inheritedOwner = false) {
  for (const entry of await readdir(directory, { withFileTypes: true })) {
    if (!entry.isDirectory() || ignored.has(entry.name)) continue
    const packageRoot = join(directory, entry.name)
    const isOwner = await syncManifest(join(packageRoot, 'package.json'), inheritedOwner)
    await walk(packageRoot, isOwner || inheritedOwner)
  }
}

await syncManifest(join(repositoryRoot, 'package.json'))
await walk(repositoryRoot)
