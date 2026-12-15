package publications

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Store(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdatePost(&post)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &post, db.Values{"published_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", &post)
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdatePost(&post)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &post, db.Values{"published_at": nil}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", &post)
}
