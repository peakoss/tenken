package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/models"
)

var _ models.Comment

func createCommentsTable(ctx context.Context) error {
	err := schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("post_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("body")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.Integer("comments_count")
	})
}
