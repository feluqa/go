package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"sync"
	"time"
)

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
