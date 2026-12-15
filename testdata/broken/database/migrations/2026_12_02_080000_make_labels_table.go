package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func makeLabelsTable(ctx context.Context) error {
	return schema.Create(ctx, "labels", func(table *schema.Blueprint) {
		table.ID()
	})
}
