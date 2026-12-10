package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	authmigrations "go.feluqa.numerimondes.com/auth/database/migrations"
	"go.laravel.com/db"
)

const (
	challengeTable = authmigrations.ChallengeTable
	cooldownTable  = authmigrations.CooldownTable
)

// SQLChallengeStore persists challenge digests and target keys in Laravel's
// configured database. The target key is expected to be an HMAC, as produced
// by OTPVerifier; raw targets and codes are never stored.
type SQLChallengeStore struct{}

type challengeRow struct {
	ID        string `db:"id"`
	TargetKey string `db:"target_key"`
	Digest    string `db:"digest"`
	ExpiresAt int64  `db:"expires_at_ns"`
	Attempts  int    `db:"attempts"`
	Consumed  bool   `db:"consumed"`
}

type cooldownRow struct {
	TargetKey string `db:"target_key"`
	Until     int64  `db:"until_ns"`
}

// Save atomically claims a target's resend cooldown and stores the challenge.
// The cooldown row is locked until commit, so concurrent app instances cannot
// both send a code for the same target inside the cooldown window.
func (SQLChallengeStore) Save(ctx context.Context, challenge Challenge, cooldown time.Duration) error {
	if err := validateChallenge(challenge); err != nil {
		return err
	}
	if cooldown < 0 {
		return errors.New("auth: resend cooldown cannot be negative")
	}
	return db.Transaction(ctx, func(tx context.Context) error {
		_, err := db.Table(cooldownTable).InsertOrIgnore(tx, db.Values{
			"target_key": challenge.TargetKey,
			"until_ns":   0,
		})
		if err != nil {
			return err
		}
		row, err := db.Table(cooldownTable).WhereEq("target_key", challenge.TargetKey).LockForUpdate().First[cooldownRow](tx)
		if err != nil {
			return err
		}
		now := time.Now().UTC().UnixNano()
		if row.Until > now {
			return ErrResendCooldown
		}
		if _, err := db.Table(cooldownTable).WhereEq("target_key", challenge.TargetKey).Update(tx, db.Values{"until_ns": now + cooldown.Nanoseconds()}); err != nil {
			return err
		}
		if err := db.Table(challengeTable).Insert(tx, challengeValues(challenge)); err != nil {
			return err
		}
		return nil
	})
}

func (SQLChallengeStore) Load(ctx context.Context, id string) (Challenge, error) {
	row, err := db.Table(challengeTable).WhereEq("id", id).First[challengeRow](ctx)
	if db.IsNotFound(err) {
		return Challenge{}, ErrChallengeNotFound
	}
	if err != nil {
		return Challenge{}, err
	}
	return decodeChallenge(row)
}

// Update serializes challenge checks. It commits attempt/consumption changes
// even when the callback returns a policy error, matching MemoryChallengeStore.
func (SQLChallengeStore) Update(ctx context.Context, id string, fn func(*Challenge) error) error {
	if fn == nil {
		return errors.New("auth: challenge update callback is required")
	}
	var policyErr error
	err := db.Transaction(ctx, func(tx context.Context) error {
		row, err := db.Table(challengeTable).WhereEq("id", id).LockForUpdate().First[challengeRow](tx)
		if db.IsNotFound(err) {
			return ErrChallengeNotFound
		}
		if err != nil {
			return err
		}
		challenge, err := decodeChallenge(row)
		if err != nil {
			return err
		}
		before := challenge
		policyErr = fn(&challenge)
		if challenge.ID != before.ID || challenge.TargetKey != before.TargetKey || challenge.Digest != before.Digest || !challenge.ExpiresAt.Equal(before.ExpiresAt) || challenge.Attempts < before.Attempts || challenge.Attempts > ChallengeMaxAttempts {
			return errors.New("auth: challenge update changed immutable data or violated attempt bounds")
		}
		_, err = db.Table(challengeTable).WhereEq("id", id).Update(tx, db.Values{
			"attempts": challenge.Attempts,
			"consumed": challenge.Consumed,
		})
		return err
	})
	if err != nil {
		return err
	}
	return policyErr
}

func (SQLChallengeStore) Delete(ctx context.Context, id string) error {
	_, err := db.Table(challengeTable).WhereEq("id", id).Delete(ctx)
	return err
}

// Cleanup removes expired challenges and cooldown rows whose window ended.
// Run it periodically from an application's scheduled maintenance task.
func (SQLChallengeStore) Cleanup(ctx context.Context, now time.Time) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		if _, err := db.Table(challengeTable).Where("expires_at_ns", "<=", now.UTC().UnixNano()).Delete(tx); err != nil {
			return err
		}
		_, err := db.Table(cooldownTable).Where("until_ns", "<=", now.UTC().UnixNano()).Delete(tx)
		return err
	})
}

func validateChallenge(challenge Challenge) error {
	if len(challenge.ID) != 64 || len(challenge.TargetKey) != 64 {
		return errors.New("auth: challenge ID and target key must be 64-character hex values")
	}
	if _, err := hex.DecodeString(challenge.ID); err != nil {
		return errors.New("auth: challenge ID must be hexadecimal")
	}
	if _, err := hex.DecodeString(challenge.TargetKey); err != nil {
		return errors.New("auth: target key must be hexadecimal")
	}
	if challenge.ExpiresAt.IsZero() || challenge.Attempts < 0 || challenge.Attempts > ChallengeMaxAttempts {
		return errors.New("auth: challenge expiry or attempt count is invalid")
	}
	return nil
}

func challengeValues(challenge Challenge) db.Values {
	return db.Values{
		"id":            challenge.ID,
		"target_key":    challenge.TargetKey,
		"digest":        hex.EncodeToString(challenge.Digest[:]),
		"expires_at_ns": challenge.ExpiresAt.UTC().UnixNano(),
		"attempts":      challenge.Attempts,
		"consumed":      challenge.Consumed,
	}
}

func decodeChallenge(row challengeRow) (Challenge, error) {
	digest, err := hex.DecodeString(row.Digest)
	if err != nil || len(digest) != sha256.Size {
		return Challenge{}, fmt.Errorf("auth: invalid stored challenge digest")
	}
	challenge := Challenge{
		ID:        row.ID,
		TargetKey: row.TargetKey,
		ExpiresAt: time.Unix(0, row.ExpiresAt).UTC(),
		Attempts:  row.Attempts,
		Consumed:  row.Consumed,
	}
	copy(challenge.Digest[:], digest)
	return challenge, nil
}
