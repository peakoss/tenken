// Package archives calls an action that authorizes itself.
package archives

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Store calls an action that authorizes.
func Store(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ArchivePost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Update calls the action only in a branch.
func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if post.PublishedAt != nil {
		if err := actions.ArchivePost(r, &post); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}

// Destroy deletes outside the branch that archives.
func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if post.PublishedAt != nil {
		if err := actions.ArchivePost(r, &post); err != nil {
			return web.Fail(err)
		}
	}

	if err := actions.DeletePost(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
