package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommentsTable(ctx context.Context) error {
	return schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("post_id").Constrained()
		table.ForeignID("user_id").Constrained()
		table.Text("body")
		table.Timestamps()
	})
}
