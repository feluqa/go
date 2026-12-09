import React from 'react'
import { createRoot } from 'react-dom/client'
import { createInertiaApp } from '@inertiajs/react'
import { resolveFeluqaPage } from 'virtual:feluqa/pages'
import { Toaster } from '../ui/primitives/sonner'

export type PageResolver = (name: string) => Promise<React.ComponentType<Record<string, unknown>>>

export async function createFeluqaApp(options: { resolve?: PageResolver } = {}) {
  return createInertiaApp({
    resolve: options.resolve ?? resolveFeluqaPage,
    setup({ el, App, props }) {
      createRoot(el).render(React.createElement(React.Fragment, null, React.createElement(App, props), React.createElement(Toaster)))
    },
  })
}

export { resolveFeluqaPage }
