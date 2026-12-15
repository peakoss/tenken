package api

import "go.laravel.com/web"

func Item[T any](data T) *web.Response {
	return web.JSON(data)
}
