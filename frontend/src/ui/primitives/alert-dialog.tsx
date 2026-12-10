'use client'

import * as React from 'react'
import { AlertDialog as SDKAlertDialog, AlertDialogBackdrop, AlertDialogClose as SDKAlertDialogClose, AlertDialogContent as SDKAlertDialogContent, AlertDialogDescription as SDKAlertDialogDescription, AlertDialogTitle as SDKAlertDialogTitle, AlertDialogTrigger as SDKAlertDialogTrigger } from '@ui-sdk/react/alert-dialog'
import { cn } from '../lib/class_names'
import { buttonVariants } from './button'

function AlertDialog(props: React.ComponentProps<typeof SDKAlertDialog>) { return <SDKAlertDialog data-slot='alert-dialog' {...props} /> }
function AlertDialogTrigger({ asChild, children, ...props }: React.ComponentProps<typeof SDKAlertDialogTrigger> & { asChild?: boolean }) { return <SDKAlertDialogTrigger data-slot='alert-dialog-trigger' render={asChild && React.isValidElement(children) ? children : undefined} {...props}>{asChild ? undefined : children}</SDKAlertDialogTrigger> }
function AlertDialogPortal({ children }: { children?: React.ReactNode }) { return <>{children}</> }
function AlertDialogOverlay({ className, ...props }: React.ComponentProps<typeof AlertDialogBackdrop>) { return <AlertDialogBackdrop data-slot='alert-dialog-overlay' className={cn('fixed inset-0 z-50 bg-black/50', className)} {...props} /> }
function AlertDialogContent({ className, children, ...props }: React.ComponentProps<typeof SDKAlertDialogContent>) { return <><AlertDialogOverlay /><SDKAlertDialogContent data-slot='alert-dialog-content' className={cn('fixed inset-0 z-50 m-auto grid h-fit max-h-[calc(100dvh-2rem)] w-full max-w-[calc(100%-2rem)] gap-4 overflow-auto rounded-lg border bg-background p-6 shadow-lg sm:max-w-lg', className)} {...props}>{children}</SDKAlertDialogContent></> }
function AlertDialogHeader({ className, ...props }: React.ComponentProps<'div'>) { return <div data-slot='alert-dialog-header' className={cn('flex flex-col gap-2 text-center sm:text-start', className)} {...props} /> }
function AlertDialogFooter({ className, ...props }: React.ComponentProps<'div'>) { return <div data-slot='alert-dialog-footer' className={cn('flex flex-col-reverse gap-2 sm:flex-row sm:justify-end', className)} {...props} /> }
function AlertDialogTitle({ className, ...props }: React.ComponentProps<typeof SDKAlertDialogTitle>) { return <SDKAlertDialogTitle data-slot='alert-dialog-title' className={cn('text-lg font-semibold', className)} {...props} /> }
function AlertDialogDescription({ className, asChild, children, ...props }: React.ComponentProps<typeof SDKAlertDialogDescription> & { asChild?: boolean }) { return <SDKAlertDialogDescription data-slot='alert-dialog-description' className={cn('text-sm text-muted-foreground', className)} render={asChild && React.isValidElement(children) ? children : undefined} {...props}>{asChild ? undefined : children}</SDKAlertDialogDescription> }
function AlertDialogAction({ className, ...props }: React.ComponentProps<typeof SDKAlertDialogClose>) { return <SDKAlertDialogClose data-slot='alert-dialog-action' data-variant='solid' className={cn(buttonVariants(), className)} {...props} /> }
function AlertDialogCancel({ className, ...props }: React.ComponentProps<typeof SDKAlertDialogClose>) { return <SDKAlertDialogClose data-slot='alert-dialog-cancel' className={cn(buttonVariants({ variant: 'outline' }), className)} {...props} /> }

export { AlertDialog, AlertDialogPortal, AlertDialogOverlay, AlertDialogTrigger, AlertDialogContent, AlertDialogHeader, AlertDialogFooter, AlertDialogTitle, AlertDialogDescription, AlertDialogAction, AlertDialogCancel }
