import { readFile, readdir, writeFile } from 'node:fs/promises'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, resolve } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { libraryConfig } from './vite.library.mjs'

const [packageDirArg, framework, configuredEntry = ''] = process.argv.slice(2)
if (!packageDirArg || !framework) {
  throw new Error('usage: node frontend/build.mjs <package-directory> <framework> [entry]')
}

const packageDir = resolve(packageDirArg)
const packageJSON = JSON.parse(readFileSync(resolve(packageDir, 'package.json'), 'utf8'))
const require = createRequire(resolve(packageDir, 'package.json'))
const resolvePackage = (name) => pathToFileURL(require.resolve(name)).href
const typescript = await import(resolvePackage('typescript'))
const ts = typescript.default
const entry = configuredEntry || await generateEntry(packageDir)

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
    paths: { '@/*': ['*'] },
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
  rootDir: packageDir,
  outDir: resolve(packageDir, 'dist/types'),
}, true)

async function generateEntry(root) {
  const files = await sourceFiles(root)
  const styles = files.includes('styles/index.css') ? ["import './styles/index.css'"] : []
  const exports = files
    .filter((file) => /\.(?:ts|tsx)$/.test(file) && file !== 'index.ts')
    .map((file) => `export * from './${file.replace(/\.(?:ts|tsx)$/, '')}'`)
  const generated = [...styles, ...exports].join('\n') + '\n'
  await writeFile(resolve(root, 'index.ts'), generated)
  return 'index.ts'
}

async function sourceFiles(root, current = '') {
  const files = []
  for (const item of await readdir(resolve(root, current), { withFileTypes: true })) {
    if (item.name === 'node_modules' || item.name === 'dist' || item.name === '.git') continue
    const relative = current ? `${current}/${item.name}` : item.name
    if (item.isDirectory()) {
      files.push(...await sourceFiles(root, relative))
    } else if (
      /\.(?:ts|tsx|css)$/.test(item.name) &&
      !/\.(?:d\.ts|test\.ts|test\.tsx|spec\.ts|spec\.tsx)$/.test(item.name) &&
      !/^vite\.config\./.test(item.name)
    ) {
      files.push(relative)
    }
  }
  return files.sort()
}
