package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(route *routing.Router, cfg *config.Config) {
	name := "home"
	route.Get("/", func(r *web.Request) *web.Response { return web.Back() }).Name(name)
}
