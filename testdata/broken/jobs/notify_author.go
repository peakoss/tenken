package jobs

import (
	"context"

	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/models"
)

type NotifyAuthor struct {
	CommentID int64
}

func (j NotifyAuthor) Handle(ctx context.Context) error {
	comment, err := model.Find[models.Comment](ctx, j.CommentID)
	if err != nil {
		return err
	}
	if err := model.Load(ctx, &comment, "post.user"); err != nil {
		return err
	}

	return mail.To(comment.Post.User).Send(ctx, mail.Message{
		Subject: "New comment on " + comment.Post.Title,
		Text:    comment.Body,
	})
}
