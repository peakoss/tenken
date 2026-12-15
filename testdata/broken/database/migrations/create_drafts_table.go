package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDraftsTable(ctx context.Context) error {
	return schema.Create(ctx, "drafts", func(table *schema.Blueprint) {
		table.ID()
	})
}
