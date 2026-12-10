import { readFile, writeFile } from 'node:fs/promises'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const frontendRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const repositoryRoot = resolve(frontendRoot, '..')
const version = process.argv[2]
if (!version) throw new Error('Usage: node sync-package-versions.mjs <version>')

// Catalog manifests inherit the release version from feluqa.json. Only the
// published npm package has its own version field, synchronized from there.
const manifest = join(repositoryRoot, 'frontend/package.json')
const pkg = JSON.parse(await readFile(manifest, 'utf8'))
pkg.version = version
await writeFile(manifest, JSON.stringify(pkg, null, 2) + '\n')

const lockfile = join(repositoryRoot, 'frontend/package-lock.json')
const lock = JSON.parse(await readFile(lockfile, 'utf8'))
lock.version = version
if (lock.packages?.['']) lock.packages[''].version = version
await writeFile(lockfile, JSON.stringify(lock, null, 2) + '\n')
