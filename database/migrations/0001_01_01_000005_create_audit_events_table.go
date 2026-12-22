package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("actor_id").Nullable().References("users").NullOnDelete()
		table.String("action")
		table.String("entity")
		table.String("entity_id").Nullable()
		table.Text("before_json").Nullable()
		table.Text("after_json").Nullable()
		table.String("request_id").Nullable()
		table.String("ip_hash").Nullable()
		table.Timestamps()

		table.Index("entity", "entity_id")
		table.Index("actor_id", "created_at")
	})
}
