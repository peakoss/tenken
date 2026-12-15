package users

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/forms"
	"app/policies"
)

func Create(r *web.Request) *web.Response {
	return inertia.Render("Users/Create")
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateUser()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[forms.StoreUser]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := actions.CreateUser(r, form)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}
