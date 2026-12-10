'use client'

import * as React from 'react'
import { Tabs as SDKTabs, TabsList as SDKTabsList, TabsPanel, TabsTab } from '@ui-sdk/react/tabs'
import { cn } from '../lib/class_names'

function Tabs({ className, ...props }: React.ComponentProps<typeof SDKTabs>) { return <SDKTabs data-slot='tabs' className={cn('flex flex-col gap-2', className)} {...props} /> }
function TabsList({ className, ...props }: React.ComponentProps<typeof SDKTabsList>) { return <SDKTabsList data-slot='tabs-list' className={cn('inline-flex h-9 w-fit items-center justify-center rounded-lg bg-muted p-0.75 text-muted-foreground', className)} {...props} /> }
function TabsTrigger({ className, ...props }: React.ComponentProps<typeof TabsTab>) { return <TabsTab data-slot='tabs-trigger' className={cn('inline-flex h-[calc(100%-1px)] flex-1 items-center justify-center gap-1.5 rounded-md border border-transparent px-2 py-1 text-sm font-medium whitespace-nowrap text-foreground transition-[color,box-shadow] focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-1 focus-visible:outline-ring disabled:pointer-events-none disabled:opacity-50 data-[selected]:bg-background data-[selected]:shadow-sm dark:text-muted-foreground dark:data-[selected]:border-input dark:data-[selected]:bg-input/30 dark:data-[selected]:text-foreground [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*="size-"])]:size-4', className)} {...props} /> }
function TabsContent({ className, ...props }: React.ComponentProps<typeof TabsPanel>) { return <TabsPanel data-slot='tabs-content' className={cn('flex-1 outline-none', className)} {...props} /> }

export { Tabs, TabsContent, TabsList, TabsTrigger }
