package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPostsTable(ctx context.Context) error {
	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title").Default("Untitled")
		table.Text("body")
		table.Timestamp("seen_at").UseCurrent().UseCurrentOnUpdate()
		table.Timestamps()
	})
}
