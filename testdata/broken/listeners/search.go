package listeners

import (
	"context"

	"go.laravel.com/inertia"

	"app/events"
)

// ReindexPost is a listener that All does not list, and it imports Inertia.
func ReindexPost(ctx context.Context, e events.PostPublished) error {
	_ = inertia.Props{}

	return nil
}

// RefreshPost is a listener that All lists.
func RefreshPost(ctx context.Context, e events.PostPublished) error {
	return nil
}

// ClearCache is a listener that All lists to run at dispatch.
func ClearCache(ctx context.Context, e events.PostPublished) error {
	return nil
}

// Describe is not a listener: it takes no context and returns no error.
func Describe(e events.PostPublished) string {
	return ""
}
