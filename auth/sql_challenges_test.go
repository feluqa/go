package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
)

func newSQLChallengeStore(t *testing.T) (context.Context, *db.DB, SQLChallengeStore) {
	t.Helper()
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx := conn.Context(context.Background())
	if _, err := (db.Migrator{DB: conn, Migrations: Migrations()}).Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	return ctx, conn, SQLChallengeStore{}
}

func sqlChallenge(idByte, targetByte byte, now time.Time) Challenge {
	id := strings.Repeat(hex.EncodeToString([]byte{idByte}), 32)
	target := strings.Repeat(hex.EncodeToString([]byte{targetByte}), 32)
	digest := sha256.Sum256([]byte("code digest"))
	return Challenge{ID: id, TargetKey: target, Digest: digest, ExpiresAt: now.Add(ChallengeTTL)}
}

func TestSQLChallengeStorePersistsDigestAndCooldown(t *testing.T) {
	ctx, conn, store := newSQLChallengeStore(t)
	now := time.Now().UTC()
	c := sqlChallenge('a', 'b', now)
	if err := store.Save(ctx, c, ResendCooldown); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load(ctx, c.ID)
	if err != nil || got != c {
		t.Fatalf("Load() = %#v, %v; want %#v", got, err, c)
	}
	if err := store.Save(ctx, sqlChallenge('c', 'b', now), ResendCooldown); !errors.Is(err, ErrResendCooldown) {
		t.Fatalf("Save inside cooldown = %v", err)
	}
	var stored string
	if err := conn.QueryRowContext(ctx, "select digest from feluqa_auth_challenges where id = ?", c.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == string(c.Digest[:]) || stored == "code digest" || len(stored) != sha256.Size*2 {
		t.Fatal("SQL challenge stored a non-hex or unexpected digest")
	}
}

func TestSQLChallengeStoreCommitsAttemptPolicyErrors(t *testing.T) {
	ctx, _, store := newSQLChallengeStore(t)
	c := sqlChallenge('d', 'e', time.Now().UTC())
	if err := store.Save(ctx, c, 0); err != nil {
		t.Fatal(err)
	}
	for attempt := 1; attempt <= ChallengeMaxAttempts; attempt++ {
		err := store.Update(ctx, c.ID, func(current *Challenge) error {
			current.Attempts++
			if attempt == ChallengeMaxAttempts {
				return ErrChallengeAttempts
			}
			return ErrInvalidCode
		})
		want := ErrInvalidCode
		if attempt == ChallengeMaxAttempts {
			want = ErrChallengeAttempts
		}
		if !errors.Is(err, want) {
			t.Fatalf("attempt %d error = %v; want %v", attempt, err, want)
		}
	}
	got, err := store.Load(ctx, c.ID)
	if err != nil || got.Attempts != ChallengeMaxAttempts {
		t.Fatalf("attempt state = %d, %v", got.Attempts, err)
	}
}

func TestSQLChallengeStoreCleanup(t *testing.T) {
	ctx, _, store := newSQLChallengeStore(t)
	base := time.Now().UTC()
	c := sqlChallenge('f', '1', base.Add(-2*ChallengeTTL))
	c.ExpiresAt = base.Add(-time.Second)
	if err := store.Save(ctx, c, time.Second); err != nil {
		t.Fatal(err)
	}
	cleanupAt := base.Add(2 * time.Second)
	if err := store.Cleanup(ctx, cleanupAt); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(ctx, c.ID); !errors.Is(err, ErrChallengeNotFound) {
		t.Fatalf("Load after cleanup = %v", err)
	}
	if err := store.Save(ctx, sqlChallenge('2', '1', cleanupAt.Add(ChallengeTTL)), time.Second); err != nil {
		t.Fatalf("Save after cooldown cleanup: %v", err)
	}
}
