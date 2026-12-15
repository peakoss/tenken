package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/comments"
	"app/handlers/posts"
	"app/handlers/publications"
	"app/handlers/sessions"
	"app/handlers/users"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", posts.Index).Name("home")
	route.Get("/posts/{post}", posts.Show).Name("posts.show")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", users.Create).Name("register")
		route.Post("/register", users.Store).Name("users.store")
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("sessions.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Delete("/logout", sessions.Destroy).Name("logout")

		route.Get("/posts/create", posts.Create).Name("posts.create")
		route.Post("/posts", posts.Store).Name("posts.store")
		route.Get("/posts/{post}/edit", posts.Edit).Name("posts.edit")
		route.Patch("/posts/{post}", posts.Update).Name("posts.update")
		route.Delete("/posts/{post}", posts.Destroy).Name("posts.destroy")

		route.Post("/posts/{post}/publication", publications.Store).Name("publications.store")
		route.Delete("/posts/{post}/publication", publications.Destroy).Name("publications.destroy")

		route.Post("/posts/{post}/comments", comments.Store).Name("comments.store")
		route.Delete("/comments/{comment}", comments.Destroy).Name("comments.destroy")
	})
}
