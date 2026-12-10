package auth

import (
	"context"
	"errors"
	"sync"
	"time"
)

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
