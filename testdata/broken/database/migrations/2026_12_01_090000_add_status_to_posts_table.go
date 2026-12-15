package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addStatusToPostsTable(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table posts "+
		"add column status text not null default 'draft'")

	return err
}
