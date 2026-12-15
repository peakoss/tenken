package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func CreateComment(post *models.Post) auth.Ability[models.User] {
	return func(context.Context, *models.User) error {
		return auth.Allow(post.PublishedAt != nil)
	}
}

func DeleteComment(comment *models.Comment) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == comment.UserID)
	}
}
