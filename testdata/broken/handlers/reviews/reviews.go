// Package reviews authorizes in helpers and loses the denial.
package reviews

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
)

// Store calls a helper that drops the denial.
func Store(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	allow(r, &post)

	if err := actions.PublishPost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func allow(r *web.Request, post *models.Post) {
	auth.Authorize(r, policies.UpdatePost(post))
}

// Update drops the denial that a helper returns.
func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	authorize(r, &post)

	if err := actions.PublishPost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func authorize(r *web.Request, post *models.Post) error {
	return auth.Authorize(r, policies.UpdatePost(post))
}
