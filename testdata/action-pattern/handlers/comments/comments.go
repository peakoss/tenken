package comments

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/forms"
	"app/models"
	"app/policies"
)

func Store(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CreateComment(&post)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[forms.StoreComment]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.CreateComment(r, &post, r.User[models.User](), form); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", &post)
}

func Destroy(r *web.Request) *web.Response {
	comment, err := model.FromRoute[models.Comment](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeleteComment(&comment)); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteComment(r, &comment); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
