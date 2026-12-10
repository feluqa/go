'use client'

import * as React from 'react'
import { Switch as SDKSwitch, SwitchThumb } from '@ui-sdk/react/switch'
import { cn } from '../lib/class_names'

function Switch({ className, children, ...props }: React.ComponentProps<typeof SDKSwitch>) {
  return <SDKSwitch data-slot='switch' className={cn('peer inline-flex h-[1.15rem] w-8 shrink-0 items-center rounded-full border border-transparent shadow-xs transition-all outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 data-[checked]:bg-primary data-[unchecked]:bg-input dark:data-[unchecked]:bg-input/80', className)} {...props}>
    {children ?? <SwitchThumb data-slot='switch-thumb' className='pointer-events-none block size-4 rounded-full bg-background transition-transform data-[checked]:translate-x-[calc(100%-2px)] data-[unchecked]:translate-x-0 rtl:data-[checked]:-translate-x-[calc(100%-2px)] dark:data-[checked]:bg-primary-foreground dark:data-[unchecked]:bg-foreground' />}
  </SDKSwitch>
}

export { Switch }
