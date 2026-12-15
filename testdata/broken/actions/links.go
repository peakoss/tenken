package actions

import (
	"context"

	"go.laravel.com/urls"
	"go.laravel.com/web"
)

// LinkPosts links to routes, some of which do not exist.
func LinkPosts(ctx context.Context) error {
	_, _ = urls.Route(ctx, "admin.dashboard")
	_, _ = urls.Route(ctx, "admin.posts.show")
	_, _ = urls.Route(ctx, "photos.show")
	_, _ = urls.Route(ctx, "photos.store")
	_, _ = urls.Route(ctx, "dashboard")
	_ = web.RedirectRoute("posts.shwo")

	return nil
}
