package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createArchivesTable(ctx context.Context) error {
	return schema.Create(ctx, "archives", func(table *schema.Blueprint) {
		table.ID()
	})
}
