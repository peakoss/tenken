// Package comments writes and dispatches in its handlers instead of in an
// action.
package comments

import (
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/events"
	"app/jobs"
	"app/models"
)

// Store writes and dispatches itself.
func Store(r *web.Request) *web.Response {
	post := models.Post{}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	if _, err := model.Query[models.Post]().WhereEq("user_id", 1).Update(r, db.Values{"title": ""}); err != nil {
		return web.Fail(err)
	}

	if err := db.Table("post_views").Insert(r, db.Values{"post_id": post.ID}); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.NotifyAuthor{CommentID: post.ID}); err != nil {
		return web.Fail(err)
	}

	return notify(r, post)
}

func notify(r *web.Request, post models.Post) *web.Response {
	if err := event.Dispatch(r, events.PostPublished{PostID: post.ID}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Index only reads, which a handler may do.
func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Latest().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	count, err := db.Table("post_views").WhereEq("post_id", 1).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"posts": posts, "views": count})
}
