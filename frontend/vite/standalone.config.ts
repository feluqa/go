import { resolve } from 'node:path'
import { defineConfig } from 'vite'
import feluqa from './index.js'

export default defineConfig({
  root: resolve(import.meta.dirname, '..'),
  plugins: feluqa({ features: ['dates', 'tables', 'media', 'richtext', 'charts'], strictVersion: false, outDir: process.env.FELUQA_OUT_DIR ? resolve(process.env.FELUQA_OUT_DIR) : resolve(import.meta.dirname, '../../panel/dist') }),
})
