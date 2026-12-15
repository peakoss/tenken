package posts

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func publish(r *web.Request, post *models.Post) error {
	return actions.PublishPost(r, post)
}
