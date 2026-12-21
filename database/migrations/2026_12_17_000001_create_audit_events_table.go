package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_events", func(table *schema.Blueprint) {
		table.ID()
		// Not a foreign key, so deleting a user leaves their trail.
		table.UUID("user_ref")
		table.String("action")
		table.String("subject")
		table.String("event_key").Unique()
		table.Timestamp("created_at")
		table.Index("user_ref", "created_at")
	})
}
