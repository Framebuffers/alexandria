package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCredentialsTable(ctx context.Context) error {
	err := schema.Create(ctx, "credentials", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("user_ref").References("users", "ref").CascadeOnDelete()
		table.String("provider")
		table.String("label")
		table.Binary("sealed")
		table.String("fingerprint")
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()
		table.Index("user_ref")
	})
	if err != nil {
		return err
	}

	// Rotating a key keeps the revoked row for the audit trail, so only active rows must be unique.
	_, err = db.Exec(ctx, "create unique index if not exists credentials_active_unique on credentials (user_ref, provider, label) where revoked_at is null")
	return err
}
