package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/api/posts"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/posts", posts.Index).Name("api.posts.index")
}
