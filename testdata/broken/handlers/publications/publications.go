// Package publications authorizes in every way the framework has, so the
// authorization rules report none of its handlers.
package publications

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/authorization"
	"app/models"
	"app/policies"
)

// PublishRequest is a form that authorizes the user.
type PublishRequest struct {
	Notify bool
}

// Authorize makes the framework authorize the user when it validates the form.
func (PublishRequest) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.CreatePost())
}

func do(err error) {
	if err != nil {
		panic(err)
	}
}

// Store passes the denial to a helper that ends the request.
func Store(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	do(err)
	do(auth.Authorize(r, policies.UpdatePost(&post)))

	do(actions.PublishPost(r, &post))

	return web.Back()
}

// Update validates a form that authorizes itself.
func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if _, err := r.Validate[PublishRequest](); err != nil {
		return web.Fail(err)
	}

	if err := actions.PublishPost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Edit fills a form that authorizes itself.
func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	var request PublishRequest
	if err := r.ValidateInto(&request); err != nil {
		return web.Fail(err)
	}

	if err := actions.PublishPost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Destroy authorizes a subject other than the logged-in user.
func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.AuthorizeFor(r, models.CurrentUser(r), policies.DeletePost(&post)); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeletePost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Create authorizes in a function of its own package.
func Create(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := authorize(r, &post); err != nil {
		return web.Fail(err)
	}

	if err := actions.PublishPost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func authorize(r *web.Request, post *models.Post) error {
	return auth.Authorize(r, policies.UpdatePost(post))
}

// Show authorizes in a function of another package.
func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := authorization.MayUpdate(r, &post); err != nil {
		return web.Fail(err)
	}

	if err := actions.PublishPost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Index acts on nothing, so it has nothing to authorize.
func Index(r *web.Request) *web.Response {
	if allowed, err := auth.Can(r, policies.CreatePost()); err != nil || !allowed {
		return web.Abort(404)
	}

	return web.Back()
}
