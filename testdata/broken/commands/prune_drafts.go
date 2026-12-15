package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
)

type PruneDrafts struct{}

func (*PruneDrafts) Name() string { return "posts:prune" }

func (*PruneDrafts) Description() string { return "Delete the drafts nobody changed in a month" }

func (*PruneDrafts) Run(ctx context.Context, c *console.Console) error {
	pruned, err := actions.PruneDrafts(ctx)
	if err != nil {
		return err
	}

	c.Infof("Pruned %d drafts.", pruned)

	return nil
}
