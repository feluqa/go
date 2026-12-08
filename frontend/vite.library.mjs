import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

export function libraryConfig({ root, entry, plugins, packageJSON }) {
  const external = [
    ...Object.keys(packageJSON.dependencies ?? {}),
    ...Object.keys(packageJSON.peerDependencies ?? {}),
  ]

  return {
    root,
    base: './',
    plugins,
    resolve: { alias: { '@': resolve(root, 'src') } },
    build: {
      manifest: true,
      outDir: 'dist',
      emptyOutDir: true,
      lib: {
        entry: resolve(root, entry),
        formats: ['es'],
        fileName: 'index',
        cssFileName: 'styles',
      },
      rollupOptions: {
        external: [...external, /^react\//, /^react-dom\//],
        output: { assetFileNames: 'assets/[name]-[hash][extname]' },
      },
    },
  }
}

export function readPackage(root) {
  return JSON.parse(readFileSync(resolve(root, 'package.json'), 'utf8'))
}
