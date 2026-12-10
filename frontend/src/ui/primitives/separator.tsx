import * as React from 'react'
import { Separator as SDKSeparator } from '@ui-sdk/react/separator'
import { cn } from '../lib/class_names'

function Separator({ className, orientation = 'horizontal', ...props }: React.ComponentProps<typeof SDKSeparator>) {
  return <SDKSeparator data-slot='separator' orientation={orientation} className={cn('shrink-0 bg-border data-[orientation=horizontal]:h-px data-[orientation=horizontal]:w-full data-[orientation=vertical]:w-px', className)} {...props} />
}

export { Separator }
