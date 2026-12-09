import React from 'react'
import { Moon } from 'lucide-react'
import { Button } from '@feluqa/frontend/ui/primitives/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@feluqa/frontend/ui/primitives/card'
import { authText } from './messages'

type AuthLayoutProps = {
  title: string
  description?: string
  logo?: React.ReactNode
  children: React.ReactNode
}

function currentLanguage(): string {
  if (typeof document === 'undefined') return 'en'
  return document.documentElement.lang.toLowerCase().startsWith('uk') ? 'uk' : 'en'
}

export function AuthLayout({ title, description, logo, children }: AuthLayoutProps) {
  const language = currentLanguage()
  const switchLanguage = (value: string) => {
    const url = new URL(window.location.href)
    url.searchParams.set('locale', value)
    window.location.assign(url.toString())
  }

  return <main className="grid min-h-svh place-items-center bg-muted/30 px-4 py-8">
    <div className="w-full max-w-md">
      <div className="mb-5 flex items-center justify-between gap-3">
        <div className="text-lg font-semibold">{logo ?? <span>Feluqa</span>}</div>
        <div className="flex items-center gap-2">
          <label className="sr-only" htmlFor="auth-locale">{authText('language', language)}</label>
          <select id="auth-locale" value={language} onChange={(event) => switchLanguage(event.target.value)} className="h-9 rounded-md border border-input bg-background px-2 text-sm">
            <option value="en">{authText('english', language)}</option>
            <option value="uk">{authText('ukrainian', language)}</option>
          </select>
          <Button type="button" variant="outline" size="icon" aria-label={authText('darkMode', language)} aria-pressed={typeof document !== 'undefined' && document.documentElement.classList.contains('dark')} onClick={() => document.documentElement.classList.toggle('dark')}>
            <Moon aria-hidden="true" />
          </Button>
        </div>
      </div>
      <Card>
        <CardHeader>
          <CardTitle className="text-xl">{title}</CardTitle>
          {description && <CardDescription>{description}</CardDescription>}
        </CardHeader>
        <CardContent>{children}</CardContent>
      </Card>
    </div>
  </main>
}
