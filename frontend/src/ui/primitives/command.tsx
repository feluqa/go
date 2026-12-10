import * as React from 'react'
import {
  Command as SDKCommand,
  CommandEmpty as SDKCommandEmpty,
  CommandGroup as SDKCommandGroup,
  CommandGroupLabel as SDKCommandGroupLabel,
  CommandInput as SDKCommandInput,
  CommandItem as SDKCommandItem,
  CommandList as SDKCommandList,
  CommandSeparator as SDKCommandSeparator,
} from '@ui-sdk/react/command'
import { SearchIcon } from 'lucide-react'
import { cn } from '../lib/class_names'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from './dialog'

function Command({ className, ...props }: React.ComponentProps<typeof SDKCommand>) {
  return <SDKCommand data-slot='command' className={cn('flex h-full w-full flex-col overflow-hidden rounded-md bg-popover text-popover-foreground', className)} {...props} />
}

function CommandDialog({
  title = 'Command Palette',
  description = 'Search for a command to run...',
  children,
  className,
  showCloseButton = true,
  ...props
}: React.ComponentProps<typeof Dialog> & { title?: string; description?: string; className?: string; showCloseButton?: boolean }) {
  return (
    <Dialog {...props}>
      <DialogHeader className='sr-only'><DialogTitle>{title}</DialogTitle><DialogDescription>{description}</DialogDescription></DialogHeader>
      <DialogContent className={cn('overflow-hidden p-0', className)} showCloseButton={showCloseButton}>
        <Command className='**:data-[slot=command-input-wrapper]:h-12 [&_[data-slot=command-group]:not([hidden])_~[data-slot=command-group]]:pt-0 [&_[data-slot=command-input-wrapper]_svg]:h-5 [&_[data-slot=command-item]_svg]:h-5 [&_[data-slot=command-item]_svg]:w-5 **:[[data-slot=command-group-label]]:px-2 **:[[data-slot=command-group-label]]:font-medium **:[[data-slot=command-group-label]]:text-muted-foreground **:[[data-slot=command-group]]:px-2 **:[[data-slot=command-input]]:h-12 **:[[data-slot=command-item]]:px-2 **:[[data-slot=command-item]]:py-3'>
          {children}
        </Command>
      </DialogContent>
    </Dialog>
  )
}

function CommandInput({ className, ...props }: React.ComponentProps<typeof SDKCommandInput>) {
  return (
    <div data-slot='command-input-wrapper' className='flex h-9 items-center gap-2 border-b px-3'>
      <SearchIcon className='size-4 shrink-0 opacity-50' aria-hidden='true' />
      <SDKCommandInput data-slot='command-input' className={cn('flex h-10 w-full rounded-md bg-transparent py-3 text-sm outline-hidden placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:opacity-50', className)} {...props} />
    </div>
  )
}

function CommandList({ className, ...props }: React.ComponentProps<typeof SDKCommandList>) {
  return <SDKCommandList data-slot='command-list' className={cn('max-h-75 scroll-py-1 overflow-x-hidden overflow-y-auto', className)} {...props} />
}

function CommandEmpty({ className, ...props }: React.ComponentProps<typeof SDKCommandEmpty>) {
  return <SDKCommandEmpty data-slot='command-empty' className={cn('py-6 text-center text-sm', className)} {...props} />
}

function CommandGroup({ className, ...props }: React.ComponentProps<typeof SDKCommandGroup>) {
  return <SDKCommandGroup data-slot='command-group' className={cn('overflow-hidden p-1 text-foreground', className)} {...props} />
}

function CommandGroupLabel({ className, ...props }: React.ComponentProps<typeof SDKCommandGroupLabel>) {
  return <SDKCommandGroupLabel data-slot='command-group-label' className={cn('px-2 py-1.5 text-xs font-medium text-muted-foreground', className)} {...props} />
}

function CommandSeparator({ className, ...props }: React.ComponentProps<typeof SDKCommandSeparator>) {
  return <SDKCommandSeparator data-slot='command-separator' className={cn('-mx-1 h-px bg-border', className)} {...props} />
}

function CommandItem({ className, ...props }: React.ComponentProps<typeof SDKCommandItem>) {
  return <SDKCommandItem data-slot='command-item' className={cn('relative flex cursor-default items-center gap-2 rounded-sm px-2 py-1.5 text-sm outline-hidden select-none data-[disabled=true]:pointer-events-none data-[highlighted=true]:bg-accent data-[highlighted=true]:text-accent-foreground [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*="size-"])]:size-4 [&_svg:not([class*="text-"])]:text-muted-foreground', className)} {...props} />
}

function CommandShortcut({ className, ...props }: React.ComponentProps<'span'>) {
  return <span data-slot='command-shortcut' className={cn('ms-auto text-xs tracking-widest text-muted-foreground', className)} {...props} />
}

export { Command, CommandDialog, CommandInput, CommandList, CommandEmpty, CommandGroup, CommandGroupLabel, CommandItem, CommandShortcut, CommandSeparator }
