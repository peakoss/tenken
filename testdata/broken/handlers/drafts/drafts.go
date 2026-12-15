// Package drafts has handlers that change something without authorizing
// first.
package drafts

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
)

// Store never authorizes.
func Store(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.PublishPost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Update authorizes too late.
func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.PublishPost(r, &post); err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdatePost(&post)); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Destroy authorizes only some of the time.
func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if post.PublishedAt != nil {
		if err := auth.Authorize(r, policies.DeletePost(&post)); err != nil {
			return web.Fail(err)
		}
	}

	if err := actions.DeletePost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Edit throws the denial away, twice.
func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	auth.Authorize(r, policies.UpdatePost(&post))
	_ = auth.Authorize(r, policies.UpdatePost(&post))

	if err := actions.PublishPost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Create hides its action in a helper.
func Create(r *web.Request) *web.Response {
	return publish(r)
}

func publish(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.PublishPost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Index writes without an action, which needs the check as well.
func Index(r *web.Request) *web.Response {
	if _, err := model.Query[models.Post]().WhereEq("user_id", 1).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
