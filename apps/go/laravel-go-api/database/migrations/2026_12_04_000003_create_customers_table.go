package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCustomersTable(ctx context.Context) error {
	return schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("phone").Length(50).Nullable()
		table.String("company").Nullable()
		table.String("city").Length(100).Nullable()
		table.String("country").Length(100).Nullable()
		table.String("status").Length(20).Default("active")
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Index("status")
		table.Index("name")
		table.Index("city", "country")
	})
}
