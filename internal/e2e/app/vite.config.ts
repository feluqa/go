import { defineConfig } from 'vite'
import feluqa from '@numerimondes/feluqa/vite'

export default defineConfig({
  plugins: [feluqa({ pages: 'resources/js/pages', features: [] })],
})
