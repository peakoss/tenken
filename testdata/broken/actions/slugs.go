package actions

import (
	"context"

	"go.laravel.com/web"
)

// PostSlug takes no context and returns no error.
func PostSlug(title string) string {
	return title
}

// RestorePost takes a request instead of a context.
func RestorePost(r *web.Request) error {
	return nil
}

// CountPosts returns no error.
func CountPosts(ctx context.Context) int {
	return 0
}

// postSlug is a helper, which the rule leaves alone.
func postSlug(title string) string {
	return title
}

var _ = postSlug
