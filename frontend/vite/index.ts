import react from '@vitejs/plugin-react'
import tailwind from '@tailwindcss/vite'
import { execFileSync } from 'node:child_process'
import { createRequire } from 'node:module'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { dirname, extname, join, relative, resolve, sep } from 'node:path'
import { fileURLToPath } from 'node:url'
import type { Plugin, PluginOption, UserConfig } from 'vite'

export type FeluqaOptions = {
  pages?: string
  modules?: string[]
  features?: string[]
  outDir?: string
  strictVersion?: boolean
}

function findPackageRoot(start: string): string {
  let current = start
  while (!existsSync(join(current, 'package.json'))) {
    const parent = dirname(current)
    if (parent === current) throw new Error('Cannot find @feluqa/frontend package root')
    current = parent
  }
  return current
}
const packageRoot = findPackageRoot(dirname(fileURLToPath(import.meta.url)))
const virtualId = 'virtual:feluqa/pages'
const resolvedVirtualId = '\0' + virtualId
const virtualFeaturesId = 'virtual:feluqa/features'
const resolvedVirtualFeaturesId = '\0' + virtualFeaturesId
const sourceExtensions = new Set(['.tsx', '.ts', '.jsx', '.js'])

function sourceFiles(dir: string): string[] {
  if (!existsSync(dir)) return []
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name)
    if (entry.isDirectory()) return sourceFiles(path)
    if (!sourceExtensions.has(extname(path)) || /\.(test|spec)\./.test(path)) return []
    return [path]
  }).sort()
}

function featureDependencies(feature: string): string[] {
  if (feature === 'dates') return ['react-day-picker', 'date-fns']
  return []
}

type PackageExtension = { id: string; root: string; metadata: Record<string, any> }

function packageExtensions(): PackageExtension[] {
  const repository = resolve(packageRoot, '..')
  const localRepository = existsSync(join(repository, 'feluqa.json'))
  const packagedRoot = join(packageRoot, 'dist', 'packages')
  const extensions: PackageExtension[] = []

  if (localRepository) {
    const visit = (directory: string) => {
      for (const entry of readdirSync(directory, { withFileTypes: true })) {
        if (!entry.isDirectory() || ['.git', 'node_modules', 'vendor', 'dist', 'frontend'].includes(entry.name)) continue
        const child = join(directory, entry.name)
        const manifest = join(child, 'package.json')
        if (existsSync(manifest)) {
          const pkg = JSON.parse(readFileSync(manifest, 'utf8'))
          if (pkg.feluqa?.id) extensions.push({ id: pkg.feluqa.id, root: child, metadata: pkg.feluqa })
        }
        visit(child)
      }
    }
    visit(repository)
  } else if (existsSync(packagedRoot)) {
    const visit = (directory: string) => {
      for (const entry of readdirSync(directory, { withFileTypes: true })) {
        if (!entry.isDirectory() || entry.name === 'frontend') continue
        const root = join(directory, entry.name)
        const manifest = join(root, 'package.json')
        if (existsSync(manifest)) {
          const pkg = JSON.parse(readFileSync(manifest, 'utf8'))
          if (pkg.feluqa?.id) extensions.push({ id: pkg.feluqa.id, root, metadata: pkg.feluqa })
        }
        visit(root)
      }
    }
    visit(packagedRoot)
  }

  return extensions.sort((a, b) => a.id.localeCompare(b.id))
}

function packageFeatures(extensions = packageExtensions()): Map<string, string> {
  const features = new Map<string, string>()
  for (const extension of extensions) {
    const directory = join(extension.root, 'frontend', 'features')
    if (!existsSync(directory)) continue
    for (const entry of readdirSync(directory, { withFileTypes: true })) {
      if (!entry.isDirectory()) continue
      const name = entry.name
      if (features.has(name)) throw new Error(`Duplicate Feluqa frontend feature "${name}" in multiple Go packages`)
      features.set(name, join(directory, name))
    }
  }
  return features
}

function isPackageOwnedSource(importer: string): boolean {
  const file = resolve(importer.split('?')[0])
  return packageExtensions().some(({ root }) => file.startsWith(join(root, 'frontend') + sep))
}

function moduleFrontend(name: string): string {
  const source = resolve(packageRoot, '..', 'modules', name, 'frontend')
  const packaged = join(packageRoot, 'dist', 'packages', 'modules', name, 'frontend')
  return existsSync(source) ? source : packaged
}

function installedFeatures(root: string, selected: string[] | undefined, available: Map<string, string>): string[] {
  const candidates = selected ?? [...available.keys()]
  const require = createRequire(join(root, 'package.json'))
  return candidates.filter((feature) => available.has(feature) && featureDependencies(feature).every((dep) => {
    try { require.resolve(dep); return true } catch { return false }
  }))
}

function checkFeatureDependencies(root: string, selected: string[], available: Map<string, string>): void {
  const require = createRequire(join(root, 'package.json'))
  for (const feature of selected) {
    if (!available.has(feature)) throw new Error(`Unknown Feluqa frontend feature "${feature}". Check the owning Go package's frontend/features directory.`)
    const missing = featureDependencies(feature).filter((dep) => {
      try { require.resolve(dep); return false } catch { return true }
    })
    if (missing.length) throw new Error(`Feluqa feature "${feature}" requires ${missing.join(', ')}; install the optional peer dependency first.`)
  }
}

function componentName(file: string, root: string): string {
  return relative(root, file).replaceAll(sep, '/').replace(/\.[^.]+$/, '')
}

function buildRegistry(root: string, options: FeluqaOptions, features: string[]): { source: string; featuresSource: string; entry: string } {
  const extensions = packageExtensions()
  const enabledExtensions = extensions.filter(({ id }) => !id.startsWith('modules/') || (options.modules ?? []).includes(id.slice('modules/'.length)))
  const appRoot = resolve(root, options.pages ?? 'resources/js/pages')
  const appFiles = sourceFiles(appRoot)
  const moduleFiles = (options.modules ?? []).flatMap((name) => sourceFiles(join(moduleFrontend(name), 'pages')).map((file) => ({ file, name, base: moduleFrontend(name) })))
  const packageFiles = extensions.filter(({ id }) => !id.startsWith('modules/')).flatMap(({ id, root: packageDir }) => sourceFiles(join(packageDir, 'frontend', 'pages')).map((file) => ({ file, id, base: join(packageDir, 'frontend', 'pages') })))
  const all = [
    ...appFiles.map((file) => ({ file, base: appRoot, priority: 0, ns: '' })),
    ...moduleFiles.map(({ file, name, base }) => ({ file, base, priority: 1, ns: `feluqa/${name}/` })),
    ...packageFiles.map(({ file, id, base }) => ({ file, base, priority: 2, ns: `feluqa/${id}/` })),
  ]
  const imports: string[] = []
  const entries: string[] = []
  const winners = new Map<string, { file: string; priority: number }>()
  for (const item of all) {
    const suffix = item.ns ? componentName(item.file, item.base).replace(/^pages\//, '') : componentName(item.file, appRoot)
    const name = item.ns ? item.ns + suffix : suffix
    const prior = winners.get(name)
    if (prior && prior.priority <= item.priority) continue
    winners.set(name, { file: item.file, priority: item.priority })
  }
  let index = 0
  for (const [name, item] of winners) {
    const id = `page${index++}`
    imports.push(`const ${id} = () => import(${JSON.stringify(item.file)})`)
    entries.push(`${JSON.stringify(name)}: ${id}`)
  }
  const appStyles = join(root, 'resources/css/app.css')
  const packageStyles = enabledExtensions.map(({ root: packageDir }) => join(packageDir, 'frontend', 'styles', 'index.css')).filter(existsSync)
  const styleImports = [existsSync(appStyles) ? appStyles : '', join(packageRoot, 'src/ui/styles/index.css'), ...packageStyles].filter(Boolean)
    .map((path) => `import ${JSON.stringify(path)};`).join('\n')
  const entry = `${styleImports}\nimport { createFeluqaApp } from ${JSON.stringify(join(packageRoot, 'src/runtime/index.ts'))};\ncreateFeluqaApp();\n`
  const source = `${imports.join('\n')}\nconst pages = {${entries.join(',')}};\nexport async function resolveFeluqaPage(name) { const load = pages[name]; if (!load) { const mod = await import(${JSON.stringify(join(packageRoot, 'src/pages/errors/UnsupportedPage.tsx'))}); return () => mod.UnsupportedPage({ component: name }); } const mod = await load(); return mod.default ?? mod[Object.keys(mod).find((key) => typeof mod[key] === 'function')]; }\n`
  const available = packageFeatures(enabledExtensions)
  const featureImports = features.map((feature) => `${JSON.stringify(feature)}: () => import(${JSON.stringify(join(available.get(feature)!, 'index.tsx'))})`)
  const featuresSource = `const features = {${featureImports.join(',')}};\nexport function resolveFeluqaFeature(name) { const load = features[name]; return load ? load() : Promise.resolve(null); }\n`
  return { source, featuresSource, entry }
}

export default function feluqa(options: FeluqaOptions = {}): PluginOption[] {
  let registry: ReturnType<typeof buildRegistry> | undefined
  const plugin: Plugin = {
    name: 'feluqa',
    enforce: 'pre',
    config(config): UserConfig {
      return {
        resolve: { dedupe: ['react', 'react-dom', '@inertiajs/react'], ['al' + 'ias']: {
          '@feluqa/frontend/ui': join(packageRoot, 'src/ui'),
          '@feluqa/frontend/runtime': join(packageRoot, 'src/runtime'),
          '@feluqa/frontend': packageRoot,
        } },
        // Vite's dev optimizer must convert ReactDOM's CommonJS client entry
        // to ESM before the Inertia bootstrap imports the named createRoot export.
        optimizeDeps: { include: ['react-dom/client'] },
        publicDir: false,
        build: { manifest: true, emptyOutDir: true, outDir: options.outDir ?? 'public/build', rollupOptions: { input: 'virtual:feluqa/entry' } },
      }
    },
    configResolved(config) {
      const root = config.root
      // The package serves multiple Feluqa language implementations. Apply the
      // Go module lock only when this app actually has a Go module root.
      if (options.strictVersion !== false && existsSync(join(root, 'go.mod'))) {
        let goVersion = ''
        try { goVersion = execFileSync('go', ['list', '-m', '-f', '{{.Version}}', 'go.feluqa.numerimondes.com'], { cwd: root, encoding: 'utf8' }).trim() }
        catch (error) { throw new Error(`Feluqa version lock could not read go.mod: ${String(error)}`) }
        // A local module selected by go.work is reported as "(devel)". In
        // that case, compare against the checked-out module's declared release
        // version so workspace development keeps the same version lock.
        if (!goVersion || goVersion === '(devel)') {
          try {
            const moduleDir = execFileSync('go', ['list', '-m', '-f', '{{.Dir}}', 'go.feluqa.numerimondes.com'], { cwd: root, encoding: 'utf8' }).trim()
            const manifestPath = join(moduleDir, 'feluqa.json')
            if (existsSync(manifestPath)) goVersion = JSON.parse(readFileSync(manifestPath, 'utf8')).version
          } catch (error) { throw new Error(`Feluqa workspace version lock could not read feluqa.json: ${String(error)}`) }
        }
        const npmVersion = JSON.parse(readFileSync(join(packageRoot, 'package.json'), 'utf8')).version
        if (goVersion.replace(/^v/, '') !== npmVersion) throw new Error(`Go module ${goVersion || '(devel)'} but npm package v${npmVersion}: update both`)
      }
      const extensions = packageExtensions()
      const enabledExtensions = extensions.filter(({ id }) => !id.startsWith('modules/') || (options.modules ?? []).includes(id.slice('modules/'.length)))
      const available = packageFeatures(enabledExtensions)
      const features = installedFeatures(root, options.features, available)
      checkFeatureDependencies(root, options.features ?? features, available)
      registry = buildRegistry(root, options, features)
    },
    async resolveId(id, importer) {
      if (id === virtualId) return resolvedVirtualId
      if (id === virtualFeaturesId) return resolvedVirtualFeaturesId
      if (id === 'virtual:feluqa/entry') return '\0virtual:feluqa/entry'
      if (importer && !id.startsWith('.') && !id.startsWith('/') && !id.startsWith('\0') && isPackageOwnedSource(importer)) {
        const resolved = await this.resolve(id, importer, { skipSelf: true })
        if (resolved) return resolved.id
        try { return createRequire(join(packageRoot, 'package.json')).resolve(id) } catch { /* Let Vite resolve host-installed optional peers. */ }
      }
    },
    load(id) {
      if (id === resolvedVirtualId) return registry?.source ?? 'export async function resolveFeluqaPage(){ throw new Error("Feluqa page registry is not ready") }'
      if (id === resolvedVirtualFeaturesId) return registry?.featuresSource ?? 'export function resolveFeluqaFeature(){ return Promise.resolve(null) }'
      if (id === '\0virtual:feluqa/entry') return registry?.entry ?? ''
    },
    closeBundle() {
      // Vite owns the manifest and output directory; no generated source is retained here.
    },
  }
  return [react(), tailwind(), plugin]
}
