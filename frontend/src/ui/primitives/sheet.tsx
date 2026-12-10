'use client'

import * as React from 'react'
import { Dialog as SDKDialog, DialogBackdrop, DialogClose as SDKDialogClose, DialogContent as SDKDialogContent, DialogDescription as SDKDialogDescription, DialogTitle as SDKDialogTitle, DialogTrigger as SDKDialogTrigger } from '@ui-sdk/react/dialog'
import { XIcon } from 'lucide-react'
import { cn } from '../lib/class_names'

function Sheet(props: React.ComponentProps<typeof SDKDialog>) { return <SDKDialog data-slot='sheet' {...props} /> }
function SheetTrigger(props: React.ComponentProps<typeof SDKDialogTrigger>) { return <SDKDialogTrigger data-slot='sheet-trigger' {...props} /> }
function SheetClose(props: React.ComponentProps<typeof SDKDialogClose>) { return <SDKDialogClose data-slot='sheet-close' {...props} /> }
function SheetPortal({ children }: { children?: React.ReactNode }) { return <>{children}</> }
function SheetOverlay({ className, ...props }: React.ComponentProps<typeof DialogBackdrop>) { return <DialogBackdrop data-slot='sheet-overlay' className={cn('fixed inset-0 z-50 bg-black/50', className)} {...props} /> }
function SheetContent({ className, children, side = 'right', ...props }: React.ComponentProps<typeof SDKDialogContent> & { side?: 'top' | 'right' | 'bottom' | 'left' }) {
  const placement = side === 'right' ? 'inset-y-0 inset-e-0 h-full w-3/4 border-s sm:max-w-sm' : side === 'left' ? 'inset-y-0 inset-s-0 h-full w-3/4 border-e sm:max-w-sm' : side === 'top' ? 'inset-x-0 top-0 h-auto border-b' : 'inset-x-0 bottom-0 h-auto border-t'
  const content = typeof children === 'function' ? children : <>{children}<SDKDialogClose aria-label='Close' className='absolute inset-e-4 top-4 rounded-xs opacity-70 hover:opacity-100'><XIcon className='size-4' /><span className='sr-only'>Close</span></SDKDialogClose></>
  return <><SheetOverlay />{React.createElement(SDKDialogContent as React.ComponentType<any>, { 'data-slot': 'sheet-content', className: cn('fixed z-50 m-auto flex flex-col gap-4 bg-background shadow-lg', placement, className), ...props, children: content })}</>
}
function SheetHeader({ className, ...props }: React.ComponentProps<'div'>) { return <div data-slot='sheet-header' className={cn('flex flex-col gap-1.5 p-4', className)} {...props} /> }
function SheetFooter({ className, ...props }: React.ComponentProps<'div'>) { return <div data-slot='sheet-footer' className={cn('mt-auto flex flex-col gap-2 p-4', className)} {...props} /> }
function SheetTitle({ className, ...props }: React.ComponentProps<typeof SDKDialogTitle>) { return <SDKDialogTitle data-slot='sheet-title' className={cn('font-semibold text-foreground', className)} {...props} /> }
function SheetDescription({ className, ...props }: React.ComponentProps<typeof SDKDialogDescription>) { return <SDKDialogDescription data-slot='sheet-description' className={cn('text-sm text-muted-foreground', className)} {...props} /> }

export { Sheet, SheetTrigger, SheetClose, SheetContent, SheetHeader, SheetFooter, SheetTitle, SheetDescription }
