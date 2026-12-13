package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorldsTable(ctx context.Context) error {
	return schema.Create(ctx, "worlds", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("random_number")
	})
}
