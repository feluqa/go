# Custom authentication

Feluqa authentication is configured per panel through `auth.Config`. Built-in flows are
schema-driven and can be replaced or disabled; custom flows implement `auth.Flow` without
depending on `panel`.

```go
authConfig := auth.New().UseAdapters(auth.Adapters{
	Register: auth.RegisterWith(users),
	SendResetLink: auth.LaravelResetLink[User](sendResetMail),
	ResetPassword: auth.LaravelResetPassword[User],
	VerifyEmail: auth.LaravelVerifyEmail[User],
})

panel := panel.New("app").Auth(authConfig)
```

## Zero-configuration user model

Zero-configuration authentication is `auth.NewForModel[User]()` — one type
parameter, no explicit adapters:

```go
panel := panel.New("app").Auth(auth.NewForModel[User]())
```

That call requires no `auth.UserStore`, no mail callback, and no broker wiring:
registration, login, forgot-password, reset-password, and verify-email all work
against the application's conventional user model with Laravel's configured
hasher, session, reset broker, signed links, and mail transport.

The type parameter is the one concession to zero configuration. `auth.New()`
stays non-generic and remains the entry point for fully custom adapters, but it
cannot resolve the application's user model on its own: Laravel for Go v0.3
records configured user providers in `Options.Users` entries whose model type
is unexported (`laravel.UserProvider`), never hands them to package
`Register` hooks through `laravel.Registrar`, and keeps both the request scope
(`internal/scope`) and the authenticated guard (`internal/authguard`) behind
internal context keys. No public API therefore lets non-generic code discover
the configured provider's concrete type, at panel mount or at request time.
REFACTOR.md section 6 anticipates exactly this: keep the public builder
non-generic and, where resolution is impossible, take the generic fallback and
document it. `NewForModel[U]` is that fallback, and the framework's own
`auth.Session[U]` middleware already requires the model type in the host
bootstrap, so no host names the model twice for auth.

`User` must be a struct with writable `Name`, `Email`, and `Password` string fields and
must implement `auth.MustVerifyEmail`. A `Phone` string field is populated only when phone
collection is enabled. Registration creates the row through the `model` package, hashes the
password with Laravel's configured hasher, signs the user into the session, and queues the
built-in verification email. The application still registers Laravel's named routes:
`password.reset` with a `{token}` parameter and `verification.verify` with `{id}` and
`{hash}` parameters.

Registration persists the account and starts the session before the verification email is
queued. If mail delivery fails, registration returns that error while the account remains
created and signed in; the user can request another link later. Password reset follows
Laravel's broker instead: a failed reset-mail delivery removes the token and is reported
internally, while the forgot-password response remains uniform for known and unknown
accounts.

`RegisterWith` uses Laravel's configured hasher and login session, while the application provides
the model-specific `auth.UserStore[User]`. Reset-link delivery is supplied as a callback to
Laravel's broker. Laravel validates reset-token expiry, hashing, and single use; the app callback
only sends the generated link. Email verification uses Laravel's signed-link API and requires a
user model implementing `auth.MustVerifyEmail`.

Phone collection is off by default. Set `auth.Config.Phone` to `auth.Phone().Optional()` or
`auth.Phone().Required()`. Add `.Verify(verifier)` for OTP verification. The built-in OTP policy
stores challenge hashes, expires challenges after five minutes, allows five checks, compares
codes in constant time, and enforces a thirty-second resend cooldown. Production delivery is an
application-provided `auth.Verifier`; Feluqa includes a development `LogVerifier` only.

Login, reset, and OTP start/check requests are rate-limited by client IP and target. IP identity
uses Laravel's trusted-proxy-aware request API. Login and registration failures use generic
messages, and forgot-password responses are kept uniform for known and unknown accounts.

Flow mutations are validated at panel startup. `Replace` and `Disable` return errors for unknown
flow IDs. User-facing strings are localized through `auth/lang/{en,uk}.json` and the shared i18n
catalog. Override individual pages under the same Inertia component names when an application
needs a different presentation; adding fields to a Go schema does not require a new page.
