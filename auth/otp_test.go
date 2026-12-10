package auth

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/web"
)

type capturedSender struct{ code string }

type allowAll struct{}

func (allowAll) Allow(context.Context, string) error { return nil }

type recordingLimiter struct{ keys []string }

func (l *recordingLimiter) Allow(_ context.Context, key string) error {
	l.keys = append(l.keys, key)
	return nil
}

func (s *capturedSender) Send(_ context.Context, _ string, code string) error {
	s.code = code
	return nil
}

func TestOTPVerifierHashExpiryAttemptsAndSingleUse(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	store := &MemoryChallengeStore{Now: func() time.Time { return now }}
	sender := &capturedSender{}
	v := &OTPVerifier{Store: store, Sender: sender, Limiter: allowAll{}, Secret: []byte(strings.Repeat("s", 32)), Now: func() time.Time { return now }}
	id, err := v.Start(ctx, "user@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if len(sender.code) != 6 {
		t.Fatalf("code length = %d", len(sender.code))
	}
	c, err := store.Load(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(c.Digest[:]), sender.code) {
		t.Fatal("challenge digest contains the raw code")
	}
	if c.ExpiresAt.Sub(now) != ChallengeTTL {
		t.Fatalf("TTL = %s", c.ExpiresAt.Sub(now))
	}
	for i := 0; i < ChallengeMaxAttempts; i++ {
		err = v.Check(ctx, id, "000000")
		if i < ChallengeMaxAttempts-1 && !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("attempt %d: %v", i+1, err)
		}
		if i == ChallengeMaxAttempts-1 && !errors.Is(err, ErrChallengeAttempts) {
			t.Fatalf("attempt limit: %v", err)
		}
	}
	if err = v.Check(ctx, id, sender.code); !errors.Is(err, ErrChallengeAttempts) {
		t.Fatalf("post-limit check = %v", err)
	}
}

func TestOTPVerifierResendCooldownAndConsume(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	store := &MemoryChallengeStore{Now: func() time.Time { return now }}
	sender := &capturedSender{}
	v := &OTPVerifier{Store: store, Sender: sender, Limiter: allowAll{}, Secret: []byte(strings.Repeat("k", 32)), Now: func() time.Time { return now }}
	id, err := v.Start(ctx, "+15555550123")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = v.Start(ctx, "+15555550123"); !errors.Is(err, ErrResendCooldown) {
		t.Fatalf("resend = %v", err)
	}
	if err = v.Check(ctx, id, sender.code); err != nil {
		t.Fatal(err)
	}
	if err = v.Check(ctx, id, sender.code); !errors.Is(err, ErrChallengeNotFound) {
		t.Fatalf("second success = %v", err)
	}
	now = now.Add(ResendCooldown)
	if _, err = v.Start(ctx, "+15555550123"); err != nil {
		t.Fatalf("start after cooldown: %v", err)
	}
}

func TestOTPVerifierCanonicalizesTargetForCooldown(t *testing.T) {
	ctx := context.Background()
	store := &MemoryChallengeStore{}
	sender := &capturedSender{}
	v := &OTPVerifier{Store: store, Sender: sender, Limiter: allowAll{}, Secret: []byte(strings.Repeat("c", 32))}
	if _, err := v.Start(ctx, " User@Example.test "); err != nil {
		t.Fatal(err)
	}
	if _, err := v.Start(ctx, "user@example.test"); !errors.Is(err, ErrResendCooldown) {
		t.Fatalf("case/space variation bypassed resend cooldown: %v", err)
	}
}

func TestOTPVerifierExpires(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	store := &MemoryChallengeStore{Now: func() time.Time { return now }}
	sender := &capturedSender{}
	v := &OTPVerifier{Store: store, Sender: sender, Limiter: allowAll{}, Secret: []byte(strings.Repeat("x", 32)), Now: func() time.Time { return now }}
	id, err := v.Start(ctx, "target")
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(ChallengeTTL)
	if err = v.Check(ctx, id, sender.code); !errors.Is(err, ErrChallengeExpired) {
		t.Fatalf("expired check = %v", err)
	}
}

func TestOTPVerifierLimitsByIPAndTarget(t *testing.T) {
	ctx := context.Background()
	limiter := &recordingLimiter{}
	sender := &capturedSender{}
	v := &OTPVerifier{Store: &MemoryChallengeStore{}, Sender: sender, Limiter: limiter, Secret: []byte(strings.Repeat("r", 32))}
	id, err := v.StartFrom(ctx, "person@example.test", "192.0.2.8")
	if err != nil {
		t.Fatal(err)
	}
	if err := v.CheckFrom(ctx, id, sender.code, "192.0.2.8", "person@example.test"); err != nil {
		t.Fatal(err)
	}
	want := []string{"otp-start:ip:192.0.2.8", "otp-start:target:" + targetKey(v.Secret, "person@example.test"), "otp-check:ip:192.0.2.8", "otp-check:target:" + targetKey(v.Secret, "person@example.test")}
	if len(limiter.keys) != len(want) {
		t.Fatalf("limiter keys = %#v", limiter.keys)
	}
	for i, key := range want {
		if limiter.keys[i] != key {
			t.Errorf("limiter key %d = %q, want %q", i, limiter.keys[i], key)
		}
	}
}

func TestOTPVerifierConsumesChallengeOnceUnderConcurrentChecks(t *testing.T) {
	ctx := context.Background()
	store := &MemoryChallengeStore{}
	sender := &capturedSender{}
	verifier := &OTPVerifier{
		Store: store, Sender: sender, Limiter: allowAll{},
		Secret: []byte(strings.Repeat("q", 32)),
	}
	id, err := verifier.Start(ctx, "person@example.test")
	if err != nil {
		t.Fatal(err)
	}

	const checks = 32
	start := make(chan struct{})
	var successes atomic.Int32
	var wait sync.WaitGroup
	for range checks {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			if err := verifier.Check(ctx, id, sender.code); err == nil {
				successes.Add(1)
			}
		}()
	}
	close(start)
	wait.Wait()
	if got := successes.Load(); got != 1 {
		t.Fatalf("successful checks = %d, want exactly one", got)
	}
	if err := verifier.Check(ctx, id, sender.code); !errors.Is(err, ErrChallengeNotFound) {
		t.Fatalf("check after concurrent consumption = %v", err)
	}
}

func TestClientIPUsesLaravelResolvedAddress(t *testing.T) {
	raw := httptest.NewRequest("GET", "/", nil)
	raw.RemoteAddr = "192.0.2.8:4312"
	request := web.NewRequest(raw)
	if got := clientIP(request); got != "192.0.2.8" {
		t.Fatalf("clientIP = %q", got)
	}
	if got := clientIP(context.Background()); got != "unknown" {
		t.Fatalf("missing request clientIP = %q", got)
	}
}

func TestLogVerifierUsesTheSecureChallengePolicy(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	store := &MemoryChallengeStore{Now: func() time.Time { return now }}
	verifier := &LogVerifier{
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		Secret:  []byte(strings.Repeat("l", 32)),
		Store:   store,
		Limiter: allowAll{},
		Now:     func() time.Time { return now },
	}
	id, err := verifier.Start(ctx, "person@example.test")
	if err != nil {
		t.Fatal(err)
	}
	challenge, err := store.Load(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if challenge.ExpiresAt.Sub(now) != ChallengeTTL {
		t.Fatalf("LogVerifier TTL = %s", challenge.ExpiresAt.Sub(now))
	}
	for attempt := 0; attempt < ChallengeMaxAttempts; attempt++ {
		err = verifier.Check(ctx, id, "invalid")
	}
	if !errors.Is(err, ErrChallengeAttempts) {
		t.Fatalf("LogVerifier attempts = %v", err)
	}
}
