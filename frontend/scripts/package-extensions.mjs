import { cp, mkdir, readdir, readFile, rm, writeFile } from 'node:fs/promises'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const scripts = dirname(fileURLToPath(import.meta.url))
const frontend = resolve(scripts, '..')
const repository = resolve(frontend, '..')
const output = join(frontend, 'dist/packages')
const ignored = new Set(['.git', 'node_modules', 'vendor', 'dist', '.cache', '.tmp', 'frontend'])

async function packageRoots(directory, inheritedOwner = false) {
  const found = []
  for (const entry of await readdir(directory, { withFileTypes: true })) {
    if (!entry.isDirectory() || ignored.has(entry.name)) continue
    const root = join(directory, entry.name)
    let nextOwner = inheritedOwner
    try {
      const pkg = JSON.parse(await readFile(join(root, 'package.json'), 'utf8'))
      if (pkg.feluqa?.id) {
        if (inheritedOwner) throw new Error(`${root}/package.json: nested Go subpackages inherit owner metadata`)
        found.push({ root, pkg })
        nextOwner = true
      }
    } catch (error) {
      if (error?.code !== 'ENOENT' && !(error instanceof SyntaxError)) throw error
    }
    found.push(...await packageRoots(root, nextOwner))
  }
  return found
}

await rm(output, { recursive: true, force: true })
await mkdir(output, { recursive: true })
for (const { root, pkg } of await packageRoots(repository)) {
  const destination = join(output, pkg.feluqa.id)
  await mkdir(destination, { recursive: true })
  await writeFile(join(destination, 'package.json'), JSON.stringify(pkg, null, 2) + '\n')
  try {
    await cp(join(root, 'frontend'), join(destination, 'frontend'), { recursive: true, force: true })
  } catch (error) {
    if (error?.code !== 'ENOENT') throw error
  }
}
