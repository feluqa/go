import { execFileSync, spawnSync } from 'node:child_process'
import { cpSync, existsSync, mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'

const frontend = fileURLToPath(new URL('..', import.meta.url))
const work = mkdtempSync(join(frontend, '.smoke-'))
const vite = join(frontend, 'node_modules/vite/bin/vite.js')
const plugin = join(frontend, 'vite/index.ts')
try {
  const local = JSON.parse(readFileSync(join(frontend, 'sources.json'), 'utf8'))
  const release = join(work, 'release')
  mkdirSync(join(release, 'scripts'), { recursive: true })

  execFileSync(process.execPath, [join(frontend, 'node_modules/typescript/bin/tsc'), '-p', 'vite/tsconfig.json'], {
    cwd: frontend, stdio: 'inherit',
  })
  cpSync(join(frontend, 'dist/vite'), join(release, 'dist/vite'), { recursive: true })
  cpSync(join(frontend, 'package.json'), join(release, 'package.json'))
  cpSync(join(frontend, 'scripts/package-extensions.mjs'), join(release, 'scripts/package-extensions.mjs'))
  const inputs = join(work, 'inputs')
  mkdirSync(inputs)
  for (const extension of local.extensions) {
    cpSync(join(frontend, extension.root), join(inputs, extension.id), { recursive: true })
    extension.root = extension.id
  }
  const module = join(inputs, 'crm', 'pages')
  mkdirSync(module, { recursive: true })
  writeFileSync(join(module, 'Owned.tsx'), 'export default function Owned() { return <div>Module page</div> }')
  writeFileSync(join(module, 'Probe.tsx'), 'export default function Probe() { return <div>Module probe</div> }')
  local.extensions.push({ id: 'modules/crm', root: 'crm' })
  const inputsManifest = join(inputs, 'sources.json')
  writeFileSync(inputsManifest, JSON.stringify(local))
  const env = { ...process.env, PATH: work, FELUQA_FRONTEND_SOURCES: inputsManifest }
  execFileSync(process.execPath, [join(release, 'scripts/package-extensions.mjs')], {
    cwd: release, env, stdio: 'inherit',
  })
  const packaged = join(release, 'dist/packages')
  if (!existsSync(join(packaged, 'panel/frontend/pages/Page.tsx')) ||
      !existsSync(join(packaged, 'modules/crm/frontend/pages/Owned.tsx'))) {
    throw new Error('prepack omitted declared pages')
  }
  const appPages = join(work, 'resources/js/pages/feluqa/crm')
  mkdirSync(appPages, { recursive: true })
  writeFileSync(join(appPages, 'Probe.tsx'), 'export default function Probe() { return <div>App probe</div> }')
  writeFileSync(join(work, 'package.json'), '{"type":"module"}')
  // The build must ignore Go manifests and work with no Go tool on PATH.
  writeFileSync(join(work, 'go.mod'), 'module app\n')
  const config = join(work, 'vite.config.ts')
  const configure = (version) => writeFileSync(config, `
import feluqa from ${JSON.stringify(plugin)}
export default {plugins: feluqa({sourceManifest: ${JSON.stringify(join(packaged, 'sources.json'))},
  inertiaContract: ${version}, modules: ['crm'], features: []})}
`)
  configure(local.inertiaContract + 1)
  const mismatch = spawnSync(process.execPath, [vite, 'build'], { cwd: work, env, encoding: 'utf8' })
  if (mismatch.status === 0 || !mismatch.stderr?.includes('Inertia contract mismatch')) {
    throw new Error(`the contract mismatch was not rejected: ${mismatch.stderr}`)
  }
  configure(local.inertiaContract)
  execFileSync(process.execPath, [vite, 'build'], { cwd: work, env, stdio: 'inherit' })
  const files = Object.keys(JSON.parse(readFileSync(join(work, 'public/build/.vite/manifest.json'), 'utf8')))
  if (!files.some((key) => key.includes('resources/js/pages/feluqa/crm/Probe.tsx')) ||
      !files.some((key) => key.includes('modules/crm/frontend/pages/Owned.tsx')) ||
      files.some((key) => key.includes('modules/crm/frontend/pages/Probe.tsx'))) {
    throw new Error('the declared module or app override was not compiled correctly')
  }
} finally {
  rmSync(work, { recursive: true, force: true })
}
console.log('Feluqa Vite smoke checks passed')
