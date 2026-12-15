package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/posts"
	"app/handlers/terms"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")
	route.View("/about", "about", nil)
	route.View("/privacy", "legal.privacy", nil)
	route.Inertia("/cookies", "Legal/Cookies")
	route.Get("/terms", terms.Show)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/posts", posts.Index).Name("posts.index")
		route.Get("/posts/create", posts.Create).Name("posts.create")
		route.Post("/posts", posts.Store).Name("posts.store")
		route.Get("/posts/{post}", posts.Show).Name("posts.show")
		route.Get("/posts/{post}/edit", posts.Edit).Name("posts.edit")
		route.Patch("/posts/{post}", posts.Update).Name("posts.update")
		route.Delete("/posts/{post}", posts.Destroy).Name("posts.destroy")
	})
}
