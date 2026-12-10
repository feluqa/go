'use client'

import * as React from 'react'
import { Select as SDKSelect, SelectGroup as SDKSelectGroup, SelectValue as SDKSelectValue, SelectTrigger as SDKSelectTrigger, SelectContent as SDKSelectContent, SelectGroupLabel, SelectItem as SDKSelectItem, SelectItemIndicator, SelectSeparator as SDKSelectSeparator, SelectScrollUpArrow, SelectScrollDownArrow } from '@ui-sdk/react/select'
import { CheckIcon, ChevronDownIcon, ChevronUpIcon } from 'lucide-react'
import { cn } from '../lib/class_names'

type SelectProps = { value?: string; defaultValue?: string; onValueChange?: (value: string) => void; children?: React.ReactNode; disabled?: boolean; required?: boolean; name?: string; placeholder?: string }
function Select({ onValueChange, ...props }: SelectProps) { return React.createElement(SDKSelect as React.ComponentType<any>, { 'data-slot': 'select', ...props, onValueChange: (value: string | null) => onValueChange?.(value ?? '') }) }
function SelectGroup(props: React.ComponentProps<typeof SDKSelectGroup>) { return <SDKSelectGroup data-slot='select-group' {...props} /> }
function SelectValue(props: React.ComponentProps<typeof SDKSelectValue>) { return <SDKSelectValue data-slot='select-value' {...props} /> }
function SelectTrigger({ className, size = 'default', children, ...props }: React.ComponentProps<typeof SDKSelectTrigger> & { size?: 'sm' | 'default' }) {
  return React.createElement(SDKSelectTrigger as React.ComponentType<any>, { 'data-slot': 'select-trigger', 'data-size': size, className: cn('flex w-fit items-center justify-between gap-2 rounded-md border border-input bg-transparent px-3 py-2 text-sm whitespace-nowrap shadow-xs disabled:cursor-not-allowed disabled:opacity-50 data-[size=default]:h-9 data-[size=sm]:h-8 dark:bg-input/30 [&_svg]:size-4', className), ...props, children: typeof children === 'function' ? children : <>{children}<ChevronDownIcon className='size-4 opacity-50' /></> })
}
function SelectContent({ className, children, side, align, ...props }: React.ComponentProps<typeof SDKSelectContent>) {
  return <SDKSelectContent data-slot='select-content' side={side} align={align} className={cn('z-50 max-h-80 min-w-32 overflow-x-hidden overflow-y-auto rounded-md border bg-popover p-1 text-popover-foreground shadow-md', className)} {...props}>{children}</SDKSelectContent>
}
function SelectLabel({ className, ...props }: React.ComponentProps<typeof SelectGroupLabel>) { return <SelectGroupLabel data-slot='select-label' className={cn('px-2 py-1.5 text-xs text-muted-foreground', className)} {...props} /> }
function SelectItem({ className, children, ...props }: React.ComponentProps<typeof SDKSelectItem>) {
  const content = typeof children === 'function' ? children : <>{children}<span className='absolute inset-e-2 flex size-3.5 items-center justify-center'><SelectItemIndicator><CheckIcon className='size-4' /></SelectItemIndicator></span></>
  return React.createElement(SDKSelectItem as React.ComponentType<any>, { 'data-slot': 'select-item', className: cn('relative flex w-full cursor-default items-center gap-2 rounded-sm py-1.5 ps-2 pe-8 text-sm outline-hidden data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground data-[disabled]:pointer-events-none data-[disabled]:opacity-50 [&_svg]:size-4', className), ...props, children: content })
}
function SelectSeparator({ className, ...props }: React.ComponentProps<typeof SDKSelectSeparator>) { return <SDKSelectSeparator data-slot='select-separator' className={cn('pointer-events-none -mx-1 my-1 h-px bg-border', className)} {...props} /> }
function SelectScrollUpButton({ className, ...props }: React.ComponentProps<typeof SelectScrollUpArrow>) { return <SelectScrollUpArrow data-slot='select-scroll-up-button' className={cn('flex cursor-default items-center justify-center py-1', className)} {...props}><ChevronUpIcon className='size-4' /></SelectScrollUpArrow> }
function SelectScrollDownButton({ className, ...props }: React.ComponentProps<typeof SelectScrollDownArrow>) { return <SelectScrollDownArrow data-slot='select-scroll-down-button' className={cn('flex cursor-default items-center justify-center py-1', className)} {...props}><ChevronDownIcon className='size-4' /></SelectScrollDownArrow> }

export { Select, SelectContent, SelectGroup, SelectItem, SelectLabel, SelectScrollDownButton, SelectScrollUpButton, SelectSeparator, SelectTrigger, SelectValue }
