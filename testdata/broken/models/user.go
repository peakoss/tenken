package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

type User struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	TrashedAt *int64 `json:"trashed_at" db:"deleted_at"`

	Password      string  `json:"password"`
	RememberToken *string `json:"-"`

	Posts      []Post `json:"posts,omitzero" model:"has_many"`
	Teams      []Tag  `model:"belongs_to_many,table=team_users"`
	PostsCount *int   `json:"posts_count,omitzero" model:"count"`
}

func (u User) MailAddress() mail.Address { return mail.Addr(u.Email) }

func (u User) AuthIdentifier() string { return "" }

func (u User) AuthPassword() string { return u.Password }

func (u User) AuthRememberToken() string { return "" }

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
