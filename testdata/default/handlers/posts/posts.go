package posts

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().
		WhereNotNull("published_at").
		With("user").
		WithCount("comments").
		Latest("published_at").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Index", inertia.Props{"posts": posts.Map(postPage)})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreatePost()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Create")
}

type StorePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (StorePost) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.CreatePost())
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Between(3, 255)),
		rule.Field(&f.Body, rule.Required, rule.Between(10, 10_000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{Title: form.Title, Body: form.Body}
	if err := model.CreateRelated(r, r.User[models.User](), &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", &post)
}

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewPost(&post)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &post, "user", "comments.user"); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{"post": postPage(post)})
}

func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdatePost(&post)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Edit", inertia.Props{"post": post})
}

type UpdatePost struct {
	Title validation.Sometimes[string] `json:"title"`
	Body  validation.Sometimes[string] `json:"body"`
}

func (UpdatePost) Authorize(r *web.Request) error {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return err
	}

	return auth.Authorize(r, policies.UpdatePost(&post))
}

func (f *UpdatePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Between(3, 255)),
		rule.Field(&f.Body, rule.Required, rule.Between(10, 10_000)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePost]()
	if err != nil {
		return web.Fail(err)
	}

	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &post, db.Values{"title": form.Title, "body": form.Body}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", &post)
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeletePost(&post)); err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Related[models.Comment](&post, "comments").Delete(ctx); err != nil {
			return err
		}

		return model.Delete(ctx, &post)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

// Author is a user as the pages show them, without their email.
type Author struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// PostPage is a post as the pages show it. Its User and Comments replace those of models.Post.
type PostPage struct {
	models.Post
	User     *Author       `json:"user,omitzero"`
	Comments []CommentPage `json:"comments,omitzero"`
}

// CommentPage is a comment as the pages show it. Its User replaces the one of models.Comment.
type CommentPage struct {
	models.Comment
	User *Author `json:"user,omitzero"`
}

func postPage(post models.Post) PostPage {
	page := PostPage{Post: post, User: author(post.User)}
	if post.Comments != nil {
		page.Comments = make([]CommentPage, len(post.Comments))
		for i, comment := range post.Comments {
			page.Comments[i] = CommentPage{Comment: comment, User: author(comment.User)}
		}
	}

	return page
}

func author(user *models.User) *Author {
	if user == nil {
		return nil
	}

	return &Author{ID: user.ID, Name: user.Name}
}
