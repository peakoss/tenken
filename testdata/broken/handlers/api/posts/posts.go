package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/models"
)

func Publish(r *web.Request) *web.Response {
	post := models.Post{Title: r.FormValue("title")}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return api.Item(post)
}
