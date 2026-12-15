// Package reactions has handlers with the names, but not the signature, of
// resource handlers.
package reactions

import (
	"context"

	"go.laravel.com/web"
)

// Store takes a context instead of a request.
func Store(ctx context.Context, post int64) error {
	return nil
}

// Destroy is generic.
func Destroy[T any](r *web.Request) *web.Response {
	return web.Back()
}
