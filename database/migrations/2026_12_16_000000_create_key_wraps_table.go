package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createKeyWrapsTable(ctx context.Context) error {
	return schema.Create(ctx, "key_wraps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("user_ref").References("users", "ref").CascadeOnDelete()
		table.String("method")
		table.Binary("salt")
		table.JSONB("kdf_params")
		table.Binary("wrapped_key")
		table.Timestamps()
		table.Unique("user_ref", "method")
	})
}
