import { execFileSync, spawnSync } from 'node:child_process'
import { cpSync, existsSync, mkdtempSync, mkdirSync, readFileSync, rmSync, symlinkSync, unlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const frontend = resolve(fileURLToPath(new URL('..', import.meta.url)))
const repo = resolve(frontend, '..')
const app = join(repo, 'internal/e2e/app')
const installedFrontend = join(app, 'node_modules/@feluqa/frontend')
const dependencyLink = join(installedFrontend, 'node_modules')
const modulePages = join(repo, 'modules/crm/frontend/pages')
const probe = `__feluqa_smoke_${process.pid}`
const modulePage = join(modulePages, `${probe}.tsx`)
const ownedPage = join(modulePages, `${probe}Owned.tsx`)
const appModuleOverride = join(app, `resources/js/pages/feluqa/crm/${probe}.tsx`)
mkdirSync(modulePages, { recursive: true })
mkdirSync(dirname(appModuleOverride), { recursive: true })
if (!existsSync(dependencyLink)) symlinkSync(join(frontend, 'node_modules'), dependencyLink, 'dir')
writeFileSync(modulePage, `export default function DiscoveryProbe() { return <div>CRM module probe</div> }\n`)
writeFileSync(ownedPage, `export default function OwnedPage() { return <div>CRM owned page</div> }\n`)
writeFileSync(appModuleOverride, `export default function DiscoveryProbe() { return <div>App override probe</div> }\n`)
try {
  execFileSync('npm', ['run', 'build:plugin'], { cwd: frontend, stdio: 'inherit' })
  execFileSync('node', [join(frontend, 'scripts/package-extensions.mjs')], { cwd: frontend, stdio: 'inherit' })
  for (const name of ['src', 'dist']) {
    rmSync(join(installedFrontend, name), { recursive: true, force: true })
    cpSync(join(frontend, name), join(installedFrontend, name), { recursive: true })
  }
  cpSync(join(frontend, 'package.json'), join(installedFrontend, 'package.json'))
  execFileSync('npm', ['run', 'build'], { cwd: app, stdio: 'inherit' })
  const manifest = JSON.parse(readFileSync(join(app, 'public/build/.vite/manifest.json'), 'utf8'))
  const keys = Object.keys(manifest)
  if (!keys.some((key) => key.includes('resources/js/pages/feluqa/panel/Page.tsx'))) {
    throw new Error('the sample app did not override Feluqa panel/Page')
  }
  if (!keys.some((key) => key.includes(`modules/crm/frontend/pages/${probe}Owned.tsx`))) {
    throw new Error('the Vite registry did not discover the CRM-owned frontend page')
  }
  if (!keys.some((key) => key.includes(`resources/js/pages/feluqa/crm/${probe}.tsx`)) || keys.some((key) => key.includes(`modules/crm/frontend/pages/${probe}.tsx`))) {
    throw new Error('the app page did not take precedence over the same-named CRM module page')
  }
  if (!existsSync(join(frontend, `dist/packages/modules/crm/frontend/pages/${probe}Owned.tsx`))) {
    throw new Error('prepack did not copy CRM-owned frontend sources under dist/packages')
  }
} finally {
  for (const path of [appModuleOverride, modulePage, ownedPage,
    join(frontend, `dist/packages/modules/crm/frontend/pages/${probe}.tsx`),
    join(frontend, `dist/packages/modules/crm/frontend/pages/${probe}Owned.tsx`)]) {
    try { unlinkSync(path) } catch { /* the generated probe may not have been copied */ }
  }
  try { unlinkSync(dependencyLink) } catch { /* the test may use installed package dependencies */ }
}

const mismatch = mkdtempSync(join(tmpdir(), 'feluqa-version-lock-'))
try {
  writeFileSync(join(mismatch, 'go.mod'), `module feluqa.versioncheck\n\ngo 1.27\n\nrequire go.feluqa.numerimondes.com v0.2.0\n\nreplace go.feluqa.numerimondes.com => ${repo}\n`)
  writeFileSync(join(mismatch, 'package.json'), '{"type":"module"}\n')
  symlinkSync(join(frontend, 'node_modules'), join(mismatch, 'node_modules'), 'dir')
  const plugin = join(frontend, 'vite/index.ts').replaceAll('\\', '/')
  writeFileSync(join(mismatch, 'vite.config.ts'), `import { defineConfig } from 'vite';\nimport feluqa from ${JSON.stringify(plugin)};\nexport default defineConfig({plugins:feluqa({features:[]})});\n`)
  const vite = join(frontend, 'node_modules/vite/bin/vite.js')
  const result = spawnSync(process.execPath, [vite, 'build', '--config', join(mismatch, 'vite.config.ts')], { cwd: mismatch, encoding: 'utf8' })
  const output = `${result.stdout}\n${result.stderr}`
  if (result.error?.code === 'EPERM') {
    console.warn('Version-lock subprocess check skipped: this environment blocks Node from starting Go.')
  } else if (result.status === 0 || !output.includes('Go module v0.2.0 but npm package v0.3.0')) {
    throw new Error(`version mismatch was not rejected clearly:\n${output}`)
  }
} finally {
  rmSync(mismatch, { recursive: true, force: true })
}

const languageNeutral = mkdtempSync(join(tmpdir(), 'feluqa-language-runtime-'))
try {
  writeFileSync(join(languageNeutral, 'package.json'), '{"type":"module"}\n')
  symlinkSync(join(frontend, 'node_modules'), join(languageNeutral, 'node_modules'), 'dir')
  const plugin = join(frontend, 'vite/index.ts').replaceAll('\\', '/')
  writeFileSync(join(languageNeutral, 'vite.config.ts'), `import { defineConfig } from 'vite';\nimport feluqa from ${JSON.stringify(plugin)};\nexport default defineConfig({plugins:feluqa({features:[]})});\n`)
  const vite = join(frontend, 'node_modules/vite/bin/vite.js')
  const result = spawnSync(process.execPath, [vite, 'build', '--config', join(languageNeutral, 'vite.config.ts')], { cwd: languageNeutral, encoding: 'utf8' })
  const output = `${result.stdout}\n${result.stderr}`
  if (result.status !== 0) throw new Error(`the shared frontend must build without a Go module/toolchain:\n${output}`)
} finally {
  rmSync(languageNeutral, { recursive: true, force: true })
}
console.log('Feluqa Vite smoke checks passed')
