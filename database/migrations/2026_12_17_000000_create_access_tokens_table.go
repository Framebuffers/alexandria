package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAccessTokensTable(ctx context.Context) error {
	err := schema.Create(ctx, "access_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("user_ref").References("users", "ref").CascadeOnDelete()
		table.String("name")
		table.String("token_hash").Unique()
		table.Binary("wrapped_key")
		table.JSONB("scopes")
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()
		table.Index("user_ref")
	})
	if err != nil {
		return err
	}

	// A revoked token's name is free again, so only active rows must be unique.
	_, err = db.Exec(ctx, "create unique index if not exists access_tokens_active_unique on access_tokens (user_ref, name) where revoked_at is null")
	return err
}
