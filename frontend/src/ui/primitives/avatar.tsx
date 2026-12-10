'use client'

import * as React from 'react'
import { Avatar as SDKAvatar, AvatarFallback as SDKAvatarFallback, AvatarImage as SDKAvatarImage } from '@ui-sdk/react/avatar'
import { cn } from '../lib/class_names'

function Avatar({ className, ...props }: React.ComponentProps<typeof SDKAvatar>) {
  return <SDKAvatar data-slot='avatar' className={cn('relative flex size-8 shrink-0 overflow-hidden rounded-full', className)} {...props} />
}
function AvatarImage({ className, ...props }: React.ComponentProps<typeof SDKAvatarImage>) {
  return <SDKAvatarImage data-slot='avatar-image' className={cn('aspect-square size-full', className)} {...props} />
}
function AvatarFallback({ className, ...props }: React.ComponentProps<typeof SDKAvatarFallback>) {
  return <SDKAvatarFallback data-slot='avatar-fallback' className={cn('flex size-full items-center justify-center rounded-full bg-muted', className)} {...props} />
}

export { Avatar, AvatarFallback, AvatarImage }
