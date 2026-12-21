package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Only a fetched norm says whether it still applies. Until then repealed is null: unknown, not false.
func addCatalogStatus(ctx context.Context) error {
	return schema.Alter(ctx, "catalog_norms", func(table *schema.Blueprint) {
		table.Boolean("repealed").Nullable()
		table.String("valid_until").Default("")
		table.Timestamp("status_retrieved_at").Nullable()
	})
}
