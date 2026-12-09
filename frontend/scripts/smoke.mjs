import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync, mkdirSync, readFileSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const frontend = resolve(fileURLToPath(new URL('..', import.meta.url)))
const repo = resolve(frontend, '..')
const app = join(repo, 'internal/e2e/app')
execFileSync('npm', ['run', 'build'], { cwd: app, stdio: 'inherit' })
const manifest = JSON.parse(readFileSync(join(app, 'public/build/.vite/manifest.json'), 'utf8'))
if (!Object.keys(manifest).some((key) => key.includes('resources/js/pages/feluqa/panel/Page.tsx'))) {
  throw new Error('the app page did not override Feluqa panel/Page in the Vite registry')
}

const mismatch = mkdtempSync(join(tmpdir(), 'feluqa-version-lock-'))
try {
  writeFileSync(join(mismatch, 'go.mod'), `module feluqa.versioncheck\n\ngo 1.27\n\nrequire go.feluqa.numerimondes.com v0.2.0\n\nreplace go.feluqa.numerimondes.com => ${repo}\n`)
  writeFileSync(join(mismatch, 'package.json'), '{"type":"module"}\n')
  symlinkSync(join(frontend, 'node_modules'), join(mismatch, 'node_modules'), 'dir')
  const plugin = join(frontend, 'vite/index.ts').replaceAll('\\', '/')
  writeFileSync(join(mismatch, 'vite.config.ts'), `import { defineConfig } from 'vite';\nimport feluqa from ${JSON.stringify(plugin)};\nexport default defineConfig({plugins:feluqa({features:[]})});\n`)
  const vite = join(frontend, 'node_modules/.bin/vite')
  const result = spawnSync(vite, ['build', '--config', join(mismatch, 'vite.config.ts')], { cwd: mismatch, encoding: 'utf8' })
  const output = `${result.stdout}\n${result.stderr}`
  if (result.status === 0 || !output.includes('Go module v0.2.0 but npm package v0.3.0')) {
    throw new Error(`version mismatch was not rejected clearly:\n${output}`)
  }
} finally {
  rmSync(mismatch, { recursive: true, force: true })
}
console.log('Feluqa Vite smoke checks passed')
