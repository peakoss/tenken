// Package authorization holds a check that lives outside the handlers.
package authorization

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/policies"
)

func MayUpdate(ctx context.Context, post *models.Post) error {
	return auth.Authorize(ctx, policies.UpdatePost(post))
}
