package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTagsTable(ctx context.Context) error {
	table := "tags"

	return schema.Create(ctx, table, func(table *schema.Blueprint) {
		table.ID()
	})
}
