package migrations

import (
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/session"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: session.CreateTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: cache.CreateTables},
	{Name: "0001_01_01_000003_create_jobs_table", Run: queue.CreateTables},
	{Name: "2026_11_10_120000_create_posts_table", Run: createPostsTable},
	{Name: "2026_11_10_130000_create_comments_table", Run: createCommentsTable},
	{Name: "2026_11_12_090000_add_published_at_to_posts_table", Run: addPublishedAtToPostsTable},
	{Name: "2026_12_01_080000_create_tags_table", Run: createTagsTable},
}
