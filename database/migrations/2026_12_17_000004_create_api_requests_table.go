package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAPIRequestsTable(ctx context.Context) error {
	return schema.Create(ctx, "api_requests", func(table *schema.Blueprint) {
		table.ID()
		// Neither is a foreign key, so deleting a user or token leaves the trail.
		table.UUID("user_ref")
		table.BigInteger("token_id")
		table.String("route")
		table.BigInteger("norm_id").Nullable()
		table.Integer("status")
		table.BigInteger("duration_ms")
		table.String("call_key").Unique()
		table.Timestamp("created_at")
		table.Index("user_ref", "created_at")
	})
}
