package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

type PruneDrafts struct{}

func (*PruneDrafts) Name() string { return "posts:prune" }

func (*PruneDrafts) Description() string { return "Delete the drafts nobody changed in a month" }

func (*PruneDrafts) Run(ctx context.Context, c *console.Console) error {
	pruned, err := model.Query[models.Post]().
		WhereNull("published_at").
		WhereLt("updated_at", date.Now(ctx).AddDate(0, -1, 0)).
		Delete(ctx)
	if err != nil {
		return err
	}

	c.Infof("Pruned %d drafts.", pruned)

	return nil
}
