'use client'

import * as React from 'react'
import { Label as SDKLabel } from '@ui-sdk/react/label'
import { cn } from '../lib/class_names'

function Label({ className, ...props }: React.ComponentProps<typeof SDKLabel>) {
  return <SDKLabel data-slot='label' className={cn('flex items-center gap-2 text-sm leading-none font-medium select-none group-data-[disabled=true]:pointer-events-none group-data-[disabled=true]:opacity-50 peer-disabled:cursor-not-allowed peer-disabled:opacity-50', className)} {...props} />
}

export { Label }
