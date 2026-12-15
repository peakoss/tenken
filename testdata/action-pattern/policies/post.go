package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func ViewPost(post *models.Post) auth.GuestAbility[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(post.PublishedAt != nil || user != nil && ownsPost(user, post))
	}
}

func CreatePost() auth.Ability[models.User] {
	return func(context.Context, *models.User) error {
		return nil
	}
}

func UpdatePost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(ownsPost(user, post))
	}
}

func DeletePost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(ownsPost(user, post))
	}
}

func ownsPost(user *models.User, post *models.Post) bool {
	return user.ID == post.UserID
}
