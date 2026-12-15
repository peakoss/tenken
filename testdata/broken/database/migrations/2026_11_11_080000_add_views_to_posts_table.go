package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addViewsToPostsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.Integer("views").Nullable()
	})
	if err != nil {
		return err
	}

	_, err = db.Table("posts").Update(ctx, db.Values{"views": 0})

	return err
}
