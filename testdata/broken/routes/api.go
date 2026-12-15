package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
)

// API registers the routes of the API, with handlers written in the route
// file.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Delete("/posts/{post}", destroy)

	route.Post("/posts/{post}/publish", func(r *web.Request) *web.Response {
		post, err := model.FromRoute[models.Post](r)
		if err != nil {
			return web.Fail(err)
		}

		if err := actions.PublishPost(r, &post); err != nil {
			return web.Fail(err)
		}
		if err := actions.DeletePost(r, &post); err != nil {
			return web.Fail(err)
		}

		return web.Back()
	})

	route.Patch("/posts/{post}", func(r *web.Request) *web.Response {
		post := models.Post{Title: r.FormValue("title")}
		if err := auth.Authorize(r, policies.UpdatePost(&post)); err != nil {
			return web.Fail(err)
		}

		return web.Fail(model.Save(r, &post))
	})
}

// version does nothing that needs a check.
func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"version": "1"})
}

func destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Fail(actions.DeletePost(r, &post))
}
