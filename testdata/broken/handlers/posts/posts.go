package posts

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/forms"
	"app/models"
	"app/policies"
)

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().With("user").WithCount("comments").Latest("published_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Index", inertia.Props{"posts": posts})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreatePost()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CreatePost()); err != nil {
		return web.Fail(err)
	}

	post, err := actions.CreatePost(r, models.CurrentUser(r), forms.StorePost{Title: form.Title, Body: form.Body})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", &post)
}

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewPost(&post)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &post, "user", "comments.user"); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{"post": post})
}

func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdatePost(&post)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Edit", inertia.Props{"post": post})
}

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdatePost(&post)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdatePost]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdatePost(r, &post, forms.UpdatePost{Title: form.Title, Body: form.Body}); err != nil {
		return web.Fail(err)
	}

	if err := publish(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", &post)
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeletePost(&post)); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeletePost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.index")
}
