import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

type LibraryConfigOptions = {
  configURL: string
  plugins: any[]
}

// libraryConfig shares Feluqa's Vite library-build defaults. A package keeps
// its framework plugins beside its source and passes them in explicitly.
export function libraryConfig({ configURL, plugins }: LibraryConfigOptions) {
  const root = fileURLToPath(new URL('.', configURL))
  const source = fileURLToPath(new URL('./src', configURL))
  const packageJSON = JSON.parse(readFileSync(new URL('./package.json', configURL), 'utf8'))
  const external = [
    ...Object.keys(packageJSON.dependencies ?? {}),
    ...Object.keys(packageJSON.peerDependencies ?? {}),
    /^react\//,
    /^react-dom\//,
  ]

  return {
    root,
    base: './',
    plugins,
    resolve: { alias: { '@': source } },
    build: {
      manifest: true,
      outDir: 'dist',
      emptyOutDir: true,
      lib: {
        entry: fileURLToPath(new URL('./src/index.ts', configURL)),
        formats: ['es'],
        fileName: 'index',
        cssFileName: 'styles',
      },
      rollupOptions: {
        external,
        output: { assetFileNames: 'assets/[name]-[hash][extname]' },
      },
    },
  }
}
