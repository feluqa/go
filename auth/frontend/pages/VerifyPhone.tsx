import React, { useEffect, useRef, useState } from 'react'
import { router, useForm } from '@inertiajs/react'
import { AuthLayout } from './AuthLayout'
import { authText } from './messages'
import type { FlowProps } from './types'
import { Button } from '@feluqa/frontend/ui/primitives/button'
import { InputOTP, InputOTPGroup, InputOTPSlot } from '@feluqa/frontend/ui/primitives/input-otp'
import { Label } from '@feluqa/frontend/ui/primitives/label'

export default function VerifyPhone(props: FlowProps) {
  const { flow, verify, links } = props
  const language = typeof document === 'undefined' ? 'en' : document.documentElement.lang
  const resendLink = links.find((link) => link.flow === 'resend')
  const changeLink = links.find((link) => link.flow === 'change-phone' || link.flow === 'login')
  const [remaining, setRemaining] = useState(Math.max(0, verify?.resendIn ?? 0))
  const codeRef = useRef<HTMLInputElement>(null)
  const form = useForm({ code: '' })
  const error = form.errors.code ?? props.errors.code

  useEffect(() => {
    if (remaining <= 0) return
    const timer = window.setTimeout(() => setRemaining((value) => Math.max(0, value - 1)), 1000)
    return () => window.clearTimeout(timer)
  }, [remaining])

  const submit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    form.post(flow.action, { preserveScroll: true, onError: () => codeRef.current?.focus() })
  }

  const resend = () => {
    router.post(resendLink?.href ?? flow.action, { intent: 'resend' }, {
      preserveScroll: true,
      onSuccess: () => setRemaining(Math.max(1, verify?.resendIn ?? 30)),
    })
  }

  const wrongNumberHref = changeLink?.href ?? '/login'
  const title = flow.id === 'verify-phone' ? authText('verifyPhoneTitle', language) : flow.title
  const description = flow.id === 'verify-phone'
    ? authText('verifyPhoneDescription', language)
    : flow.description

  return <AuthLayout title={title} description={description}>
    <div className="grid gap-5">
      <p className="text-sm text-muted-foreground" aria-live="polite">
        {verify?.target ? `${verify.target} · ${verify.channel}` : flow.description}
      </p>
      {props.status && <p role="status" aria-live="polite" className="text-sm">{props.status}</p>}
      <form onSubmit={submit} className="grid gap-4">
        <div className="grid justify-items-center gap-2">
          <Label htmlFor="verification-code">{authText('verificationCode', language)}</Label>
          <InputOTP
            ref={codeRef}
            id="verification-code"
            name="code"
            value={form.data.code}
            onChange={(code) => form.setData('code', code)}
            maxLength={6}
            pattern="^[0-9]*$"
            inputMode="numeric"
            autoComplete="one-time-code"
            aria-label={authText('verificationCode', language)}
            aria-invalid={error ? true : undefined}
            aria-describedby={error ? 'verification-code-error' : undefined}
            disabled={form.processing}
            containerClassName="justify-center"
          >
            <InputOTPGroup>
              {Array.from({ length: 6 }, (_, index) => <InputOTPSlot key={index} index={index} />)}
            </InputOTPGroup>
          </InputOTP>
          {error && <p id="verification-code-error" role="alert" aria-live="polite" className="text-sm text-destructive">{error}</p>}
        </div>
        <Button type="submit" disabled={form.processing || form.data.code.length !== 6} className="w-full">
          {form.processing ? authText('processing', language) : title}
        </Button>
      </form>
      <div className="flex flex-col items-center gap-3 text-sm">
        {remaining > 0
          ? <p role="status" aria-live="polite" className="text-muted-foreground">{authText('resendIn', language, { seconds: remaining })}</p>
          : <Button type="button" variant="link" disabled={form.processing} onClick={resend}>{form.processing ? authText('sending', language) : authText('resend', language)}</Button>}
        <a href={wrongNumberHref} className="text-primary underline-offset-4 hover:underline">{authText('wrongNumber', language)}</a>
      </div>
    </div>
  </AuthLayout>
}
