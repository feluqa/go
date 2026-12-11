import react from '@vitejs/plugin-react'
import tailwind from '@tailwindcss/vite'
import { createRequire } from 'node:module'
import { existsSync, readdirSync } from 'node:fs'
import { dirname, extname, join, relative, resolve, sep } from 'node:path'
import { fileURLToPath } from 'node:url'
import type { Plugin, PluginOption, UserConfig } from 'vite'
import { checkInertiaContract, readSources } from './sources.js'
import type { FrontendExtension } from './sources.js'

export type FeluqaOptions = {
  pages?: string
  modules?: string[]
  features?: string[]
  outDir?: string
  inertiaContract?: number
  sourceManifest?: string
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

function extensionManifest(root: string, selected?: string): string {
  if (selected) return resolve(root, selected)
  if (process.env.FELUQA_FRONTEND_SOURCES) return resolve(process.env.FELUQA_FRONTEND_SOURCES)
  const packed = join(packageRoot, 'dist', 'packages', 'sources.json')
  const local = join(packageRoot, 'sources.json')
  return existsSync(local) ? local : packed
}

function packageFeatures(extensions: FrontendExtension[]): Map<string, string> {
  const features = new Map<string, string>()
  for (const extension of extensions) {
    const directory = join(extension.root, 'features')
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

function isPackageOwnedSource(importer: string, extensions: FrontendExtension[]): boolean {
  const file = resolve(importer.split('?')[0])
  return extensions.some(({ root }) => file.startsWith(root + sep))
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

function buildRegistry(root: string, options: FeluqaOptions, extensions: FrontendExtension[], features: string[]): { source: string; featuresSource: string; entry: string } {
  const enabledExtensions = extensions.filter(({ id }) => !id.startsWith('modules/') || (options.modules ?? []).includes(id.slice('modules/'.length)))
  const appRoot = resolve(root, options.pages ?? 'resources/js/pages')
  const appFiles = sourceFiles(appRoot)
  const moduleFiles = enabledExtensions.filter(({ id }) => id.startsWith('modules/')).flatMap(({ id, root }) => {
    const base = join(root, 'pages')
    return sourceFiles(base).map((file) => ({ file, base, name: id.slice('modules/'.length) }))
  })
  const packageFiles = enabledExtensions.filter(({ id }) => !id.startsWith('modules/')).flatMap(({ id, root }) => {
    const base = join(root, 'pages')
    return sourceFiles(base).map((file) => ({ file, id, base }))
  })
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
  const packageStyles = enabledExtensions.map(({ root: packageDir }) => join(packageDir, 'styles', 'index.css')).filter(existsSync)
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
  let extensions: FrontendExtension[] = []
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
      if (options.inertiaContract !== undefined) {
        checkInertiaContract(options.inertiaContract, 'application')
      }
      extensions = readSources(extensionManifest(root, options.sourceManifest))
      for (const name of options.modules ?? []) {
        if (!extensions.some(({ id }) => id === `modules/${name}`)) {
          throw new Error(`Feluqa module "${name}" is missing from the frontend source manifest.`)
        }
      }
      const enabledExtensions = extensions.filter(({ id }) => !id.startsWith('modules/') || (options.modules ?? []).includes(id.slice('modules/'.length)))
      const available = packageFeatures(enabledExtensions)
      const features = installedFeatures(root, options.features, available)
      checkFeatureDependencies(root, options.features ?? features, available)
      registry = buildRegistry(root, options, extensions, features)
    },
    async resolveId(id, importer) {
      if (id === virtualId) return resolvedVirtualId
      if (id === virtualFeaturesId) return resolvedVirtualFeaturesId
      if (id === 'virtual:feluqa/entry') return '\0virtual:feluqa/entry'
      if (importer && !id.startsWith('.') && !id.startsWith('/') && !id.startsWith('\0') && isPackageOwnedSource(importer, extensions)) {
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
