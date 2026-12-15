package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ArchivePosts writes in a loop outside a transaction.
func ArchivePosts(ctx context.Context, posts []models.Post) error {
	for i := range posts {
		if err := model.Delete(ctx, &posts[i]); err != nil {
			return err
		}
	}

	return nil
}

// TransferPost writes twice outside a transaction.
func TransferPost(ctx context.Context, post *models.Post, to *models.User) error {
	post.UserID = to.ID
	if err := model.Save(ctx, post); err != nil {
		return err
	}

	return model.Increment(ctx, to, "posts_count", 1)
}

// RenamePost writes twice in one transaction.
func RenamePost(ctx context.Context, post *models.Post, title string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		post.Title = title
		if err := model.Save(ctx, post); err != nil {
			return err
		}

		return model.Increment(ctx, post, "revisions", 1)
	})
}

// CountPost writes once, which needs no transaction.
func CountPost(ctx context.Context, post *models.Post) error {
	return model.Increment(ctx, post, "views", 1)
}
