package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/forms"
	"app/models"
)

type PostSummary struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[forms.ListPosts]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Post]().WhereNotNull("published_at").Latest("published_at")
	if filters.Search != nil {
		query = query.WhereLike("title", "%"+*filters.Search+"%", false)
	}

	posts, err := query.Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts.Map(func(post models.Post) PostSummary {
		return PostSummary{ID: post.ID, Title: post.Title}
	}))
}
