package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRBAC(ctx context.Context) error {
	if err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Boolean("is_system").Default(false)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("key").Unique()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "permission_role", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.Timestamps()
		table.Unique("role_id", "permission_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "role_user", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.Timestamps()
		table.Unique("user_id", "role_id")
	})
}
