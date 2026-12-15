package posts

import (
	"go.laravel.com/web"
)

// Publish is not one of the resource handlers.
func Publish(r *web.Request) *web.Response {
	return web.Back()
}

// PerPage is no handler at all.
func PerPage() int {
	return 15
}

func archive(r *web.Request) *web.Response {
	return web.Back()
}

var _ = archive
