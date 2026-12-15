package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ListPosts struct {
	Search *string `json:"search"`
}

func (f *ListPosts) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Between(2, 100)),
	)
}

type PostSummary struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[ListPosts]()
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
