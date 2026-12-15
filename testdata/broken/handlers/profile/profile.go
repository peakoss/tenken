// Package profile reads the request into models instead of forms.
package profile

import (
	"go.laravel.com/web"

	"app/models"
)

// Profile embeds a model, so it fills the model's columns too.
type Profile struct {
	models.User
}

// Name is a form of its own.
type Name struct {
	Name string
}

// Update fills models from the request.
func Update(r *web.Request) *web.Response {
	if _, err := r.Validate[models.User](); err != nil {
		return web.Fail(err)
	}
	if _, err := r.Bind[Profile](); err != nil {
		return web.Fail(err)
	}
	var user models.User
	if err := r.JSONInto(&user); err != nil {
		return web.Fail(err)
	}

	// A form of its own, and one that embeds attributes without an ID.
	if _, err := r.Validate[Name](); err != nil {
		return web.Fail(err)
	}
	if _, err := r.Validate[models.PostAttributes](); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
