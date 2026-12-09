import React from 'react'
import { AuthLayout } from './AuthLayout'
import { SchemaForm } from './SchemaForm'
import type { FlowProps } from './types'

export function FlowPage(props: FlowProps) {
  return <AuthLayout title={props.flow.title} description={props.flow.description}>
    <SchemaForm {...props} />
    {props.links.length > 0 && <nav aria-label="Authentication links" className="mt-5 flex flex-wrap justify-center gap-x-4 gap-y-2 text-sm">
      {props.links.map((link) => <a key={`${link.flow}-${link.href}`} href={link.href} className="text-primary underline-offset-4 hover:underline">{link.label}</a>)}
    </nav>}
  </AuthLayout>
}
