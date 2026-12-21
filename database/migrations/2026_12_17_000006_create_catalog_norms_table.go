package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The catalogue is what one user's own requests returned, so it is theirs alone. It never holds law
// text: BCN's terms forbid building a copy of its service.
func createCatalogNormsTable(ctx context.Context) error {
	return schema.Create(ctx, "catalog_norms", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("user_ref").References("users", "ref").CascadeOnDelete()
		table.BigInteger("norm_id")
		table.String("number")
		table.Text("title")
		table.String("published_on")
		table.Timestamp("first_retrieved_at")
		table.Timestamp("retrieved_at")
		table.Unique("user_ref", "norm_id")
	})
}
