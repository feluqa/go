'use client'

import * as React from 'react'
import { ScrollArea as SDKScrollArea, ScrollAreaViewport, ScrollAreaContent, ScrollAreaScrollbar, ScrollAreaThumb, ScrollAreaCorner } from '@ui-sdk/react/scroll-area'
import { cn } from '../lib/class_names'

type Props = React.ComponentProps<typeof SDKScrollArea> & { orientation?: 'vertical' | 'horizontal' }
function ScrollArea({ className, children, orientation = 'vertical', ...props }: Props) {
  return <SDKScrollArea data-slot='scroll-area' className={cn('relative', className)} {...props}>
    <ScrollAreaViewport data-slot='scroll-area-viewport' className={cn('size-full rounded-[inherit] outline-none', orientation === 'horizontal' && 'overflow-x-auto!')}>
      <ScrollAreaContent>{children}</ScrollAreaContent>
    </ScrollAreaViewport>
    <ScrollBar orientation={orientation} />
    <ScrollAreaCorner />
  </SDKScrollArea>
}
function ScrollBar({ className, orientation = 'vertical', ...props }: React.ComponentProps<typeof ScrollAreaScrollbar>) {
  return <ScrollAreaScrollbar data-slot='scroll-area-scrollbar' orientation={orientation} className={cn('flex touch-none p-px select-none', orientation === 'vertical' ? 'h-full w-2.5 border-l border-l-transparent' : 'h-2.5 flex-col border-t border-t-transparent', className)} {...props}>
    <ScrollAreaThumb data-slot='scroll-area-thumb' className='relative flex-1 rounded-full bg-border' />
  </ScrollAreaScrollbar>
}

export { ScrollArea, ScrollBar }
