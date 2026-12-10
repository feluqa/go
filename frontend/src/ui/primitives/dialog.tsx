'use client'

import * as React from 'react'
import { Dialog as SDKDialog, DialogBackdrop, DialogClose as SDKDialogClose, DialogContent as SDKDialogContent, DialogDescription as SDKDialogDescription, DialogTitle as SDKDialogTitle, DialogTrigger as SDKDialogTrigger } from '@ui-sdk/react/dialog'
import { XIcon } from 'lucide-react'
import { cn } from '../lib/class_names'

function Dialog(props: React.ComponentProps<typeof SDKDialog>) { return <SDKDialog data-slot='dialog' {...props} /> }
function DialogTrigger({ asChild, children, ...props }: React.ComponentProps<typeof SDKDialogTrigger> & { asChild?: boolean }) { return <SDKDialogTrigger data-slot='dialog-trigger' render={asChild && React.isValidElement(children) ? children : undefined} {...props}>{asChild ? undefined : children}</SDKDialogTrigger> }
function DialogPortal({ children }: { children?: React.ReactNode }) { return <>{children}</> }
function DialogClose({ asChild, children, ...props }: React.ComponentProps<typeof SDKDialogClose> & { asChild?: boolean }) { return <SDKDialogClose data-slot='dialog-close' render={asChild && React.isValidElement(children) ? children : undefined} {...props}>{asChild ? undefined : children}</SDKDialogClose> }
function DialogOverlay({ className, ...props }: React.ComponentProps<typeof DialogBackdrop>) { return <DialogBackdrop data-slot='dialog-overlay' className={cn('fixed inset-0 z-50 bg-black/50', className)} {...props} /> }
function DialogContent({ className, children, showCloseButton = true, ...props }: React.ComponentProps<typeof SDKDialogContent> & { showCloseButton?: boolean }) {
  const content = typeof children === 'function' || !showCloseButton ? children : <>{children}<SDKDialogClose aria-label='Close' className='absolute inset-e-4 top-4 rounded-xs opacity-70 hover:opacity-100'><XIcon className='size-4' /><span className='sr-only'>Close</span></SDKDialogClose></>
  return <><DialogOverlay />{React.createElement(SDKDialogContent as React.ComponentType<any>, { ...props, 'data-slot': 'dialog-content', className: cn('fixed inset-0 z-50 m-auto grid h-fit max-h-[calc(100dvh-2rem)] w-full max-w-[calc(100%-2rem)] gap-4 overflow-auto rounded-lg border bg-background p-6 shadow-lg sm:max-w-lg', className), children: content })}</>
}
function DialogHeader({ className, ...props }: React.ComponentProps<'div'>) { return <div data-slot='dialog-header' className={cn('flex flex-col gap-2 text-center sm:text-start', className)} {...props} /> }
function DialogFooter({ className, ...props }: React.ComponentProps<'div'>) { return <div data-slot='dialog-footer' className={cn('flex flex-col-reverse gap-2 sm:flex-row sm:justify-end', className)} {...props} /> }
function DialogTitle({ className, ...props }: React.ComponentProps<typeof SDKDialogTitle>) { return <SDKDialogTitle data-slot='dialog-title' className={cn('text-lg leading-none font-semibold', className)} {...props} /> }
function DialogDescription({ className, asChild, children, ...props }: React.ComponentProps<typeof SDKDialogDescription> & { asChild?: boolean }) { return <SDKDialogDescription data-slot='dialog-description' className={cn('text-sm text-muted-foreground', className)} render={asChild && React.isValidElement(children) ? children : undefined} {...props}>{asChild ? undefined : children}</SDKDialogDescription> }

export { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogOverlay, DialogPortal, DialogTitle, DialogTrigger }
