import * as React from 'react'
import { cn } from './class_names'

type Props = React.HTMLAttributes<HTMLElement> & { children?: React.ReactNode }

function Slot({ children, ...props }: Props) {
  if (!React.isValidElement(children)) return null
  const child = children as React.ReactElement<Record<string, unknown>>
  return React.cloneElement(child, {
    ...props,
    ...child.props,
    className: cn(props.className, child.props.className as string | undefined),
  } as Record<string, unknown>)
}

export { Slot }
