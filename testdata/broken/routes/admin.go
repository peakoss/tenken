package routes

import (
	"go.laravel.com/routing"

	"app/handlers/posts"
)

// Admin registers routes under the prefixes of groups, and a resource.
func Admin(route *routing.Router) {
	admin := route.Prefix("/admin").Name("admin.")
	admin.Get("/", posts.Index).Name("dashboard")

	admin.Name("posts.").Group(func(route *routing.Router) {
		route.Get("/posts/{post}", posts.Show).Name("show")
	})

	route.Resource("photos", routing.Resource{Index: posts.Index, Show: posts.Show})
}
