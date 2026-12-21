package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// What the catalogue can be filtered by. Not every BCN service sends these, so they start empty.
func addCatalogFilters(ctx context.Context) error {
	return schema.Alter(ctx, "catalog_norms", func(table *schema.Blueprint) {
		table.String("type").Default("")
		table.JSONB("agencies").Default(db.Raw("'[]'::jsonb"))
		table.JSONB("subjects").Default(db.Raw("'[]'::jsonb"))
	})
}
