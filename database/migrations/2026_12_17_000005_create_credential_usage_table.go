package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCredentialUsageTable(ctx context.Context) error {
	return schema.Create(ctx, "credential_usage", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("credential_id")
		table.Date("day")
		// One row per call to BCN. request_key is the api_requests.call_key that made it.
		table.String("call_key").Unique()
		table.String("request_key")
		table.Timestamp("created_at")
		table.Index("credential_id", "day")
	})
}
