package commands

import (
	"context"

	"go.laravel.com/console"

	"app/handlers/welcome"
)

// PublishScheduled is a command that All does not list, and it imports a
// handler.
type PublishScheduled struct{}

func (*PublishScheduled) Name() string { return "posts:publish" }

func (*PublishScheduled) Description() string { return "Publish the posts that are due" }

func (*PublishScheduled) Run(ctx context.Context, c *console.Console) error {
	_ = welcome.Show

	return nil
}
