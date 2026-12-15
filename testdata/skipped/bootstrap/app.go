package bootstrap

import (
	laravel "go.laravel.com"

	"app/routes"
)

func Options() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{Web: routes.Web, API: routes.API}}
}
