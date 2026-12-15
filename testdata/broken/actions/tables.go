package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

// CountViews names tables that no migration creates.
func CountViews(ctx context.Context) error {
	if _, err := db.Table("post_views").Count(ctx); err != nil {
		return err
	}
	if _, err := db.Table("posts as p").Count(ctx); err != nil {
		return err
	}
	if _, err := db.Table("legacy_orders").Count(ctx); err != nil {
		return err
	}
	if _, err := db.Table("audit_log").Count(ctx); err != nil {
		return err
	}
	if _, err := db.Table("sessions").Count(ctx); err != nil {
		return err
	}
	if _, err := db.Table("failed_jobs").Count(ctx); err != nil {
		return err
	}
	if _, err := db.Table("cache_locks").Count(ctx); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "comment", nil); err != nil {
		return err
	}
	_, err := model.Query[models.Post]().Join("tags", "tags.id", "=", "posts.tag_id").Get(ctx)

	return err
}
