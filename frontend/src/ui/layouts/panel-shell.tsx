import type { ReactNode } from 'react'

export type PanelShellProps = {
  brand: ReactNode
  navigation?: ReactNode
  account?: ReactNode
  toolbar?: ReactNode
  children: ReactNode
  className?: string
}

/** Structural application shell; navigation, account UI, and page content stay caller-owned. */
export function PanelShell({
  brand,
  navigation,
  account,
  toolbar,
  children,
  className,
}: PanelShellProps) {
  return (
    <div className={['fu-panel-shell', className].filter(Boolean).join(' ')}>
      <aside className="fu-panel-sidebar" aria-label="Application navigation">
        <div className="fu-panel-brand">{brand}</div>
        <nav className="fu-panel-navigation">{navigation}</nav>
        {account ? <div className="fu-panel-account">{account}</div> : null}
      </aside>
      <div className="fu-panel-workspace">
        <header className="fu-panel-toolbar">{toolbar}</header>
        <main className="fu-panel-content">{children}</main>
      </div>
    </div>
  )
}
