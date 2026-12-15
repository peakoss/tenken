package listeners

import (
	"context"

	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

func NotifyAuthor(ctx context.Context, e events.CommentPosted) error {
	comment, err := model.Query[models.Comment]().With("post.user").Find(ctx, e.CommentID)
	if err != nil {
		return err
	}

	return mail.To(comment.Post.User).Send(ctx, mail.Message{
		Subject: "New comment on " + comment.Post.Title,
		Text:    comment.Body,
	})
}
