'use client'

import * as React from 'react'
import { Checkbox as SDKCheckbox, CheckboxIndicator } from '@ui-sdk/react/checkbox'
import { CheckIcon } from 'lucide-react'
import { cn } from '../lib/class_names'

function Checkbox({ className, children, ...props }: React.ComponentProps<typeof SDKCheckbox>) {
  return <SDKCheckbox data-slot='checkbox' className={cn('peer size-4 shrink-0 rounded-lg border border-input shadow-xs transition-shadow outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 data-[checked]:border-primary data-[checked]:bg-primary data-[checked]:text-primary-foreground dark:bg-input/30 dark:aria-invalid:ring-destructive/40 dark:data-[checked]:bg-primary', className)} {...props}>
    {children ?? <CheckboxIndicator data-slot='checkbox-indicator' className='flex items-center justify-center text-current transition-none'><CheckIcon className='size-3.5' /></CheckboxIndicator>}
  </SDKCheckbox>
}

export { Checkbox }
