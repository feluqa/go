import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { libraryConfig } from '../../view/frontend/vite.library'

export default libraryConfig({
  configURL: import.meta.url,
  plugins: [react(), tailwindcss()],
})
