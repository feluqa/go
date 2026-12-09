package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net"
	"strings"
	"sync"
	"time"

	"go.laravel.com/rate"
	"go.laravel.com/web"
)

const (
	ChallengeTTL         = 5 * time.Minute
	ChallengeMaxAttempts = 5
	ResendCooldown       = 30 * time.Second
)

var (
	ErrChallengeNotFound = errors.New("auth: challenge not found")
	ErrChallengeExpired  = errors.New("auth: challenge expired")
	ErrChallengeAttempts = errors.New("auth: too many challenge attempts")
	ErrResendCooldown    = errors.New("auth: resend cooldown active")
	ErrInvalidCode       = errors.New("auth: invalid verification code")
)

// Challenge contains only the keyed digest of a code; raw OTP values are
// never passed to or retained by a ChallengeStore.
type Challenge struct {
	ID, TargetKey string
	Digest        [sha256.Size]byte
	ExpiresAt     time.Time
	Attempts      int
	Consumed      bool
}

// ChallengeStore persists only challenge digests. Update must atomically
// load, modify, and store a challenge so concurrent checks cannot exceed the
// attempt limit or consume a code more than once. Save must enforce cooldown
// for a targetKey across all service instances.
type ChallengeStore interface {
	Save(context.Context, Challenge, time.Duration) error
	Load(context.Context, string) (Challenge, error)
	Update(context.Context, string, func(*Challenge) error) error
	Delete(context.Context, string) error
}

// CodeSender delivers an OTP without exposing the code in the result.
type CodeSender interface {
	Send(context.Context, string, string) error
}

// RateLimiter is implemented by LaravelRateLimiter or by an app's own store.
type RateLimiter interface {
	Allow(context.Context, string) error
}

// LaravelRateLimiter applies the v0.3 token-bucket limiter per attempt key.
type LaravelRateLimiter struct{ Limit rate.Limit }

func (l LaravelRateLimiter) Allow(ctx context.Context, key string) error {
	limit := l.Limit
	if limit == (rate.Limit{}) {
		limit = rate.PerMinute(5)
	}
	_, err := rate.Attempt(ctx, key, limit)
	return err
}

// OTPVerifier creates short-lived, single-use OTP challenges.
type OTPVerifier struct {
	Store   ChallengeStore
	Sender  CodeSender
	Limiter RateLimiter
	Secret  []byte
	Random  io.Reader
	Now     func() time.Time
}

func (v *OTPVerifier) Start(ctx context.Context, target string) (string, error) {
	return v.StartFrom(ctx, target, clientIP(ctx))
}

// StartFrom adds per-IP and per-target Laravel rate limits when configured.
func (v *OTPVerifier) StartFrom(ctx context.Context, target, ip string) (string, error) {
	if err := v.ready(); err != nil {
		return "", err
	}
	target = canonicalTarget(target)
	if target == "" {
		return "", errors.New("auth: OTP target is required")
	}
	targetDigest := targetKey(v.Secret, target)
	if err := v.limitIP(ctx, "otp-start", ip); err != nil {
		return "", err
	}
	if err := v.limitTarget(ctx, "otp-start", targetDigest); err != nil {
		return "", err
	}
	code, err := v.code()
	if err != nil {
		return "", err
	}
	id, err := token(v.random())
	if err != nil {
		return "", err
	}
	key := targetDigest
	now := v.now()
	challenge := Challenge{ID: id, TargetKey: key, Digest: v.digest(key, code), ExpiresAt: now.Add(ChallengeTTL)}
	if err := v.Store.Save(ctx, challenge, ResendCooldown); err != nil {
		return "", err
	}
	if err := v.Sender.Send(ctx, target, code); err != nil {
		_ = v.Store.Delete(ctx, id)
		return "", err
	}
	return id, nil
}

func (v *OTPVerifier) Check(ctx context.Context, id, code string) error {
	return v.CheckFrom(ctx, id, code, clientIP(ctx), "")
}

// CheckFrom checks a code and applies per-IP and per-target rate limits.
func (v *OTPVerifier) CheckFrom(ctx context.Context, id, code, ip, target string) error {
	if err := v.ready(); err != nil {
		return err
	}
	if err := v.limitIP(ctx, "otp-check", ip); err != nil {
		return err
	}
	challenge, err := v.Store.Load(ctx, id)
	if err != nil {
		return err
	}
	if target != "" && targetKey(v.Secret, canonicalTarget(target)) != challenge.TargetKey {
		return ErrChallengeNotFound
	}
	if err := v.limitTarget(ctx, "otp-check", challenge.TargetKey); err != nil {
		return err
	}
	return v.Store.Update(ctx, id, func(c *Challenge) error {
		now := v.now()
		if c.Consumed {
			return ErrChallengeNotFound
		}
		if !now.Before(c.ExpiresAt) {
			return ErrChallengeExpired
		}
		if c.Attempts >= ChallengeMaxAttempts {
			return ErrChallengeAttempts
		}
		c.Attempts++
		got := v.digest(c.TargetKey, code)
		if subtle.ConstantTimeCompare(got[:], c.Digest[:]) != 1 {
			if c.Attempts >= ChallengeMaxAttempts {
				return ErrChallengeAttempts
			}
			return ErrInvalidCode
		}
		c.Consumed = true
		return nil
	})
}

func (v *OTPVerifier) ready() error {
	if v.Store == nil || v.Sender == nil {
		return errors.New("auth: OTP requires a challenge store and code sender")
	}
	if len(v.Secret) < 32 {
		return errors.New("auth: OTP secret must contain at least 32 bytes")
	}
	return nil
}
func (v *OTPVerifier) limitIP(ctx context.Context, operation, ip string) error {
	limiter := v.Limiter
	if limiter == nil {
		limiter = LaravelRateLimiter{}
	}
	if ip == "" {
		ip = "unknown"
	}
	if err := limiter.Allow(ctx, operation+":ip:"+ip); err != nil {
		return err
	}
	return nil
}
func (v *OTPVerifier) limitTarget(ctx context.Context, operation, target string) error {
	limiter := v.Limiter
	if limiter == nil {
		limiter = LaravelRateLimiter{}
	}
	if target == "" {
		return errors.New("auth: OTP rate limit requires a target")
	}
	if err := limiter.Allow(ctx, operation+":target:"+target); err != nil {
		return err
	}
	return nil
}

func clientIP(ctx context.Context) string {
	if r, ok := ctx.(*web.Request); ok {
		if ip := r.IP(); ip != "" {
			return ip
		}
		if r.RemoteAddr != "" {
			if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
				return host
			}
			return r.RemoteAddr
		}
	}
	return "unknown"
}
func (v *OTPVerifier) random() io.Reader {
	if v.Random != nil {
		return v.Random
	}
	return rand.Reader
}
func (v *OTPVerifier) now() time.Time {
	if v.Now != nil {
		return v.Now()
	}
	return time.Now()
}
func (v *OTPVerifier) code() (string, error) {
	n, err := rand.Int(v.random(), big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
func (v *OTPVerifier) digest(target, code string) [sha256.Size]byte {
	m := hmac.New(sha256.New, v.Secret)
	_, _ = io.WriteString(m, target+"\x00"+code)
	var out [sha256.Size]byte
	copy(out[:], m.Sum(nil))
	return out
}
func targetKey(secret []byte, target string) string {
	m := hmac.New(sha256.New, secret)
	_, _ = io.WriteString(m, target)
	return hex.EncodeToString(m.Sum(nil))
}

// canonicalTarget makes case-insensitive identifiers and surrounding
// whitespace share one cooldown and rate-limit bucket. Phone numbers remain
// otherwise unchanged so applications can apply their own numbering rules.
func canonicalTarget(target string) string { return strings.ToLower(strings.TrimSpace(target)) }
func token(r io.Reader) (string, error) {
	b := make([]byte, 32)
	if _, err := io.ReadFull(r, b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// LogVerifier is a development-only verifier that writes codes to a logger.
type LogVerifier struct {
	Logger  *slog.Logger
	Secret  []byte
	Store   ChallengeStore
	Limiter RateLimiter
	Random  io.Reader
	Now     func() time.Time
	mu      sync.Mutex
	inner   *OTPVerifier
}

type logCodeSender struct{ logger *slog.Logger }

func (s logCodeSender) Send(ctx context.Context, target, code string) error {
	s.logger.WarnContext(ctx, "development verification code", "target", target, "code", code)
	return nil
}

func (v *LogVerifier) Start(ctx context.Context, target string) (string, error) {
	verifier, err := v.verifier()
	if err != nil {
		return "", err
	}
	return verifier.Start(ctx, target)
}
func (v *LogVerifier) Check(ctx context.Context, id, code string) error {
	verifier, err := v.verifier()
	if err != nil {
		return err
	}
	return verifier.Check(ctx, id, code)
}

func (v *LogVerifier) verifier() (*OTPVerifier, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.inner != nil {
		return v.inner, nil
	}
	if len(v.Secret) == 0 {
		v.Secret = make([]byte, 32)
		if _, err := io.ReadFull(rand.Reader, v.Secret); err != nil {
			return nil, err
		}
	}
	if len(v.Secret) < 32 {
		return nil, errors.New("auth: LogVerifier secret must contain at least 32 bytes")
	}
	logger := v.Logger
	if logger == nil {
		logger = slog.Default()
	}
	store := v.Store
	if store == nil {
		store = &MemoryChallengeStore{Now: v.Now}
	}
	v.inner = &OTPVerifier{Store: store, Sender: logCodeSender{logger: logger}, Limiter: v.Limiter, Secret: v.Secret, Random: v.Random, Now: v.Now}
	return v.inner, nil
}

// MemoryChallengeStore is a concurrency-safe process-local store, suitable
// for tests and single-process development. Production applications should
// provide a shared persistent ChallengeStore.
type MemoryChallengeStore struct {
	mu         sync.Mutex
	challenges map[string]Challenge
	lastSent   map[string]time.Time
	Now        func() time.Time
}

func (s *MemoryChallengeStore) Save(ctx context.Context, c Challenge, cooldown time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.init()
	now := time.Now()
	if s.Now != nil {
		now = s.Now()
	}
	if last, ok := s.lastSent[c.TargetKey]; ok && now.Sub(last) < cooldown {
		return ErrResendCooldown
	}
	if _, ok := s.challenges[c.ID]; ok {
		return errors.New("auth: duplicate challenge")
	}
	s.challenges[c.ID] = c
	s.lastSent[c.TargetKey] = now
	return nil
}
func (s *MemoryChallengeStore) Load(ctx context.Context, id string) (Challenge, error) {
	if err := ctx.Err(); err != nil {
		return Challenge{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.challenges[id]
	if !ok {
		return Challenge{}, ErrChallengeNotFound
	}
	return c, nil
}
func (s *MemoryChallengeStore) Update(ctx context.Context, id string, fn func(*Challenge) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.challenges[id]
	if !ok {
		return ErrChallengeNotFound
	}
	err := fn(&c)
	s.challenges[id] = c
	return err
}
func (s *MemoryChallengeStore) Delete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.challenges, id)
	return nil
}
func (s *MemoryChallengeStore) init() {
	if s.challenges == nil {
		s.challenges = map[string]Challenge{}
	}
	if s.lastSent == nil {
		s.lastSent = map[string]time.Time{}
	}
}
