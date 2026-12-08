import { readFile } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { dirname, resolve } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { libraryConfig, readPackage } from './vite.library.mjs'

const [packageDirArg, framework, entry] = process.argv.slice(2)
if (!packageDirArg || !framework || !entry) {
  throw new Error('usage: node frontend/build.mjs <package-directory> <framework> <entry>')
}

const packageDir = resolve(packageDirArg)
const packageJSON = readPackage(packageDir)
const require = createRequire(resolve(packageDir, 'package.json'))
const resolvePackage = (name) => pathToFileURL(require.resolve(name)).href
const typescript = await import(resolvePackage('typescript'))
const ts = typescript.default

const frontendDir = dirname(fileURLToPath(import.meta.url))
const configPath = resolve(frontendDir, 'typescript.json')
const buildConfigPath = resolve(frontendDir, 'typescript.declarations.json')
const sharedCompilerOptions = JSON.parse(await readFile(configPath, 'utf8')).compilerOptions
const declarationOptions = JSON.parse(await readFile(buildConfigPath, 'utf8')).compilerOptions
const sourceFile = resolve(packageDir, entry)

function compile(options, emit = false) {
  const program = ts.createProgram([sourceFile], {
    ...sharedCompilerOptions,
    baseUrl: packageDir,
    paths: { '@/*': ['src/*'] },
    ...options,
  })
  const diagnostics = ts.getPreEmitDiagnostics(program)
  if (diagnostics.length) {
    console.error(ts.formatDiagnosticsWithColorAndContext(diagnostics, {
      getCurrentDirectory: ts.sys.getCurrentDirectory,
      getCanonicalFileName: (file) => file,
      getNewLine: () => ts.sys.newLine,
    }))
    process.exitCode = 1
    return
  }
  if (emit) {
    const emitted = program.emit()
    if (emitted.emitSkipped) process.exitCode = 1
  }
}

compile({ noEmit: true })
if (process.exitCode) process.exit(process.exitCode)

const plugins = []
if (framework === 'react') {
  const react = await import(resolvePackage('@vitejs/plugin-react'))
  plugins.push(react.default())
  if (packageJSON.dependencies?.['@tailwindcss/vite'] || packageJSON.devDependencies?.['@tailwindcss/vite']) {
    const tailwind = await import(resolvePackage('@tailwindcss/vite'))
    plugins.push(tailwind.default())
  }
} else {
  throw new Error(`Feluqa frontend does not support framework ${JSON.stringify(framework)}`)
}

const vite = await import(resolvePackage('vite'))
await vite.build(libraryConfig({ root: packageDir, entry, plugins, packageJSON }))

compile({
  ...declarationOptions,
  noEmit: false,
  rootDir: resolve(packageDir, 'src'),
  outDir: resolve(packageDir, 'dist/types'),
}, true)
