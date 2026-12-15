// Package about names Inertia pages in the Component method of a page type.
package about

import (
	"go.laravel.com/web"
)

// Page names a page that has no component.
type Page struct{}

func (Page) Component() string { return "About" }

// Dashboard names a page that has one.
type Dashboard struct{}

func (Dashboard) Component() string { return "Posts/Index" }

func Show(r *web.Request) *web.Response { return web.Back() }
