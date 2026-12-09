import React from 'react'

export function UnsupportedPage({ component }: { component: string }) {
  return (
    <main role="alert" style={{ padding: '2rem', fontFamily: 'system-ui, sans-serif' }}>
      <h1>Page unavailable</h1>
      <p>The page component <code>{component}</code> is not registered in this frontend build.</p>
    </main>
  )
}
