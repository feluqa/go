'use client'

import * as React from 'react'
import { Tooltip as SDKTooltip, TooltipContent as SDKTooltipContent, TooltipTrigger as SDKTooltipTrigger } from '@ui-sdk/react/tooltip'
import { cn } from '../lib/class_names'

function TooltipProvider({ children }: { children?: React.ReactNode; delayDuration?: number }) { return <>{children}</> }
function Tooltip(props: React.ComponentProps<typeof SDKTooltip>) { return <SDKTooltip data-slot='tooltip' {...props} /> }
function TooltipTrigger({ asChild, children, ...props }: React.ComponentProps<typeof SDKTooltipTrigger> & { asChild?: boolean }) { return <SDKTooltipTrigger data-slot='tooltip-trigger' render={asChild && React.isValidElement(children) ? children : undefined} {...props}>{asChild ? undefined : children}</SDKTooltipTrigger> }
function TooltipContent({ className, sideOffset = 0, children, ...props }: React.ComponentProps<typeof SDKTooltipContent>) {
  return <SDKTooltipContent data-slot='tooltip-content' sideOffset={sideOffset} className={cn('z-50 w-fit rounded-md bg-primary px-3 py-1.5 text-xs text-balance text-primary-foreground shadow-md', className)} {...props}>{children}</SDKTooltipContent>
}

export { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger }
