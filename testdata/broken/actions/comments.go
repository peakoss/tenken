package actions

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/forms"
	"app/jobs"
	"app/models"
)

func CreateComment(ctx context.Context, post *models.Post, author *models.User, form forms.StoreComment) error {
	comment := models.Comment{PostID: post.ID, UserID: author.ID, Body: form.Body}
	if err := model.Create(ctx, &comment); err != nil {
		return err
	}

	_, err := queue.Dispatch(ctx, jobs.NotifyAuthor{CommentID: comment.ID})

	return err
}

func DeleteComment(ctx context.Context, comment *models.Comment) error {
	return model.Delete(ctx, comment)
}
