'use client'

import * as React from 'react'
import { Popover as SDKPopover, PopoverTrigger as SDKPopoverTrigger, PopoverContent as SDKPopoverContent } from '@ui-sdk/react/popover'
import { cn } from '../lib/class_names'

function Popover(props: React.ComponentProps<typeof SDKPopover>) { return <SDKPopover data-slot='popover' {...props} /> }
function PopoverTrigger({ asChild, children, ...props }: React.ComponentProps<typeof SDKPopoverTrigger> & { asChild?: boolean }) { return <SDKPopoverTrigger data-slot='popover-trigger' render={asChild && React.isValidElement(children) ? children : undefined} {...props}>{asChild ? undefined : children}</SDKPopoverTrigger> }
function PopoverContent({ className, align = 'center', sideOffset = 4, ...props }: React.ComponentProps<typeof SDKPopoverContent>) { return <SDKPopoverContent data-slot='popover-content' align={align} sideOffset={sideOffset} className={cn('z-50 w-72 rounded-md border bg-popover p-4 text-popover-foreground shadow-md outline-hidden', className)} {...props} /> }
function PopoverAnchor(props: React.ComponentProps<'div'>) { return <div data-slot='popover-anchor' {...props} /> }

export { Popover, PopoverTrigger, PopoverContent, PopoverAnchor }
