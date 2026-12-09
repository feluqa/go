import { toast } from 'sonner'

type Effect = { kind?: string; message?: string; level?: string; href?: string; table?: string; form?: string; data?: Record<string, unknown>; text?: string }

export function applyFeluqaEffects(value: unknown, currentForm?: { name: string; reset: () => void; setData: (key: string, value: any) => void }) {
  if (!Array.isArray(value)) return
  for (const effect of value as Effect[]) {
    switch (effect.kind) {
      case 'notify': case 'haltModal': {
        const notify = effect.level === 'error' ? toast.error : effect.level === 'warning' ? toast.warning : effect.level === 'info' ? toast.info : toast.success
        notify(effect.message ?? '')
        break
      }
      case 'redirect': if (effect.href) window.location.assign(effect.href); break
      case 'refreshTable': window.dispatchEvent(new CustomEvent('feluqa:refreshTable', { detail: { table: effect.table } })); break
      case 'resetForm': if (!effect.form || effect.form === currentForm?.name) currentForm?.reset(); break
      case 'setFormData': if (effect.data) for (const [key, item] of Object.entries(effect.data)) currentForm?.setData(key, item); break
      case 'closeModal': window.dispatchEvent(new CustomEvent('feluqa:closeModal')); break
      case 'copyToClipboard': if (effect.text) void navigator.clipboard?.writeText(effect.text); break
    }
  }
}

export function inertiaFlash(page: unknown): unknown {
  const flash = (page as { flash?: Record<string, unknown> } | null)?.flash
  return flash?.['feluqa.effects']
}
