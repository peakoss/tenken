package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createPostViewsTable(ctx context.Context) error {
	_, err := db.Exec(ctx, "CREATE TABLE IF NOT EXISTS post_views (post_id bigint)")

	return err
}
