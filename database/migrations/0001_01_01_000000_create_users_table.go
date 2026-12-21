package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		// The only thing other tables may know a user by.
		table.UUID("ref").Default(db.Raw("gen_random_uuid()")).Unique()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.RememberToken()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	// Addresses that differ only in capitals are one account.
	_, err = db.Exec(ctx, "create unique index if not exists users_email_lower_unique on users (lower(email))")
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
