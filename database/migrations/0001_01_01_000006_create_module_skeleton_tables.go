package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createModuleSkeletonTables(ctx context.Context) error {
	if err := schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "suppliers", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "items", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("unit").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "quotations", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Unique()
		table.ForeignID("customer_id").Constrained().CascadeOnDelete()
		table.String("status").Default("draft")
		table.Decimal("total", 18, 2).Default(0)
		table.Timestamp("issued_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "contracts", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Unique()
		table.ForeignID("quotation_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("customer_id").Constrained().CascadeOnDelete()
		table.String("status").Default("draft")
		table.Decimal("total", 18, 2).Default(0)
		table.Timestamp("signed_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "purchase_requests", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Unique()
		table.ForeignID("requester_id").Nullable().References("users").NullOnDelete()
		table.String("status").Default("draft")
		table.Text("notes").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "purchase_orders", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Unique()
		table.ForeignID("supplier_id").Constrained().CascadeOnDelete()
		table.ForeignID("purchase_request_id").Nullable().Constrained().NullOnDelete()
		table.String("status").Default("draft")
		table.Decimal("total", 18, 2).Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "stock_movements", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Unique()
		table.ForeignID("item_id").Constrained().CascadeOnDelete()
		table.String("warehouse")
		table.String("movement")
		table.Decimal("quantity", 18, 2)
		table.String("reference").Nullable()
		table.Timestamp("posted_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "assets", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("category").Nullable()
		table.Timestamp("acquired_at").Nullable()
		table.Decimal("acquired_cost", 18, 2).Default(0)
		table.String("status").Default("active")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "employees", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("email").Nullable()
		table.String("title").Nullable()
		table.String("status").Default("active")
		table.Timestamp("hired_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "leave_requests", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Unique()
		table.ForeignID("employee_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.String("status").Default("draft")
		table.Timestamp("start_date").Nullable()
		table.Timestamp("end_date").Nullable()
		table.Text("reason").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "journals", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Unique()
		table.String("status").Default("draft")
		table.String("period")
		table.Text("description").Nullable()
		table.Timestamp("posted_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "project_tasks", func(table *schema.Blueprint) {
		table.ID()
		table.String("project")
		table.String("name")
		table.String("status").Default("draft")
		table.Decimal("weight", 8, 2).Default(0)
		table.Timestamp("due_date").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "basts", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Unique()
		table.String("project")
		table.String("status").Default("draft")
		table.Timestamp("approved_at").Nullable()
		table.Timestamps()
	})
}
