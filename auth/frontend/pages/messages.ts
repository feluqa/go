const messages = {
  en: {
    language: 'Language',
    english: 'English',
    ukrainian: 'Ukrainian',
    darkMode: 'Toggle dark mode',
    submit: 'Continue',
    processing: 'Please wait…',
    errors: 'Please correct the fields below.',
    verificationCode: 'Verification code',
    verifyPhoneTitle: 'Verify your phone',
    verifyPhoneDescription: 'Enter the code sent to your phone.',
    resend: 'Resend code',
    resendIn: 'Resend available in {seconds}s',
    wrongNumber: 'Wrong number? Change it',
    sending: 'Sending…',
  },
  uk: {
    language: 'Мова',
    english: 'Англійська',
    ukrainian: 'Українська',
    darkMode: 'Перемкнути темну тему',
    submit: 'Продовжити',
    processing: 'Зачекайте…',
    errors: 'Виправте поля нижче.',
    verificationCode: 'Код підтвердження',
    verifyPhoneTitle: 'Підтвердьте номер телефону',
    verifyPhoneDescription: 'Введіть код, надісланий на ваш телефон.',
    resend: 'Надіслати код повторно',
    resendIn: 'Повторне надсилання через {seconds} с',
    wrongNumber: 'Неправильний номер? Змініть його',
    sending: 'Надсилання…',
  },
} as const

export type AuthMessageKey = keyof typeof messages.en

export function authText(key: AuthMessageKey, lang?: string, values: Record<string, string | number> = {}): string {
  const language = lang?.toLowerCase().startsWith('uk') ? 'uk' : 'en'
  let value: string = messages[language][key]
  for (const [name, replacement] of Object.entries(values)) value = value.replace(`{${name}}`, String(replacement))
  return value
}
