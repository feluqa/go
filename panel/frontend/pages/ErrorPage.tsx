import React from 'react'

export default function PanelError({ status, title, message }: { status?: number; title?: string; message?: string }) {
  return <main className="fu-error" role="alert"><span>{status ?? 500}</span><h1>{title ?? 'Something went wrong'}</h1><p>{message ?? 'The request could not be completed.'}</p></main>
}
