package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/forms"
	"app/models"
)

func CreatePost(ctx context.Context, author *models.User, form forms.StorePost) (models.Post, error) {
	post := models.Post{Title: form.Title, Body: form.Body}
	if err := model.CreateRelated(ctx, author, &post); err != nil {
		return models.Post{}, err
	}

	return post, nil
}

func UpdatePost(ctx context.Context, post *models.Post, form forms.UpdatePost) error {
	return model.Update(ctx, post, db.Values{"title": form.Title, "body": form.Body})
}

func PublishPost(ctx context.Context, post *models.Post) error {
	return model.Update(ctx, post, db.Values{"published_at": date.Now(ctx)})
}

func UnpublishPost(ctx context.Context, post *models.Post) error {
	return model.Update(ctx, post, db.Values{"published_at": nil})
}

func DeletePost(ctx context.Context, post *models.Post) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Related[models.Comment](post, "comments").Delete(ctx); err != nil {
			return err
		}

		return model.Delete(ctx, post)
	})
}

func PruneDrafts(ctx context.Context) (int64, error) {
	return model.Query[models.Post]().
		WhereNull("published_at").
		WhereLt("updated_at", date.Now(ctx).AddDate(0, -1, 0)).
		Delete(ctx)
}
