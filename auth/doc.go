// Package auth defines replaceable authentication flows and verification
// services. Phone collection is opt-in through Config.Phone; configured OTP
// verification runs as a registration Step and returns challenge metadata in
// Outcome.Verify for the HTTP transport to expose to the verification page.
// The package has no dependency on the panel assembly package. Production OTP
// verification can use SQLChallengeStore. Feluqa's application entry point
// installs Provider automatically, registering the package-owned migrations
// with Laravel. Applications using Laravel directly can install Provider in
// Options.Packages. Its provider registers challenge cleanup with Laravel's
// scheduler, so apps do not need to wire a maintenance task themselves.
package auth
