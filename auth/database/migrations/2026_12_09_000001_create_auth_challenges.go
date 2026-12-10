package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// ChallengeTable stores hashed one-time verification challenges.
const ChallengeTable = "feluqa_auth_challenges"

// CooldownTable stores per-target resend cooldowns.
const CooldownTable = "feluqa_auth_challenge_cooldowns"

// createChallengeMigration creates the durable OTP challenge and cooldown tables.
func createChallengeMigration() db.Migration {
	return db.Migration{
		Name: "2026_12_09_000001_create_feluqa_auth_challenges",
		Run:  createChallengeTables,
	}
}

func createChallengeTables(ctx context.Context) error {
	if err := schema.Create(ctx, ChallengeTable, func(table *schema.Blueprint) {
		table.String("id").Length(64).Primary()
		table.String("target_key").Length(64).Index()
		table.String("digest").Length(64)
		table.BigInteger("expires_at_ns")
		table.Integer("attempts").Unsigned()
		table.Boolean("consumed")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, CooldownTable, func(table *schema.Blueprint) {
		table.String("target_key").Length(64).Primary()
		table.BigInteger("until_ns").Unsigned()
	})
}
