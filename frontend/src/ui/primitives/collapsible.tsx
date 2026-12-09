'use client'

import * as React from 'react'
import { Collapsible as SDKCollapsible, CollapsiblePanel, CollapsibleTrigger as SDKCollapsibleTrigger } from '@ui-sdk/react/collapsible'

function Collapsible(props: React.ComponentProps<typeof SDKCollapsible>) { return <SDKCollapsible data-slot='collapsible' {...props} /> }
function CollapsibleTrigger(props: React.ComponentProps<typeof SDKCollapsibleTrigger>) { return <SDKCollapsibleTrigger data-slot='collapsible-trigger' {...props} /> }
function CollapsibleContent(props: React.ComponentProps<typeof CollapsiblePanel>) { return <CollapsiblePanel data-slot='collapsible-content' {...props} /> }

export { Collapsible, CollapsibleContent, CollapsibleTrigger }
