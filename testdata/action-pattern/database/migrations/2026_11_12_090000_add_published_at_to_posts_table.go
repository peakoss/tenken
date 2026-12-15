package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPublishedAtToPostsTable(ctx context.Context) error {
	return schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.Timestamp("published_at").Nullable().Index()
	})
}
