package actions

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/models"
	"app/policies"
)

// ArchivePost authorizes before it changes anything.
func ArchivePost(ctx context.Context, post *models.Post) error {
	if err := auth.Authorize(ctx, policies.DeletePost(post)); err != nil {
		return err
	}

	return model.Delete(ctx, post)
}
