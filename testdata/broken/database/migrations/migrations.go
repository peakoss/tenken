package migrations

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/queue"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: cache.CreateTables},
	{Name: "0001_01_01_000003_create_jobs_table", Run: queue.CreateTables},
	{Name: "2026_11_10_120000_create_posts_table", Run: createPostsTable},
	{Name: "2026_11_10_130000_create_comments_table", Run: createCommentsTable},
	{Name: "2026_11_12_090000_add_published_at_to_posts_table", Run: addPublishedAtToPostsTable},
	{Name: "2026_12_01_080000_create_post_views_table", Run: createPostViewsTable},
	{Name: "2026_12_01_090000_add_status_to_posts_table", Run: addStatusToPostsTable},
	{Name: "2026_12_02_080000_make_labels_table", Run: makeLabelsTable},
	{Name: "2026_12_03_080000_create_articles_table", Run: createPostsTable},
	{Name: "2026_12_04_080000_add_slug_to_posts_table", Run: func(context.Context) error { return nil }},
	{Name: "2026_11_11_080000_add_views_to_posts_table", Run: addViewsToPostsTable},
	{Name: "2026_11_10_120000_create_posts_table", Run: createPostsTable},
	{Name: "create_drafts_table", Run: createDraftsTable},
}
