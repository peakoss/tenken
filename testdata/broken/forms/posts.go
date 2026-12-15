package forms

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type StorePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Between(3, 255)),
		rule.Field(&f.Body, rule.Required, rule.Between(10, 10_000)),
	)
}

type UpdatePost struct {
	Title validation.Sometimes[string] `json:"title"`
	Body  validation.Sometimes[string] `json:"body"`
}

func (f *UpdatePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Between(3, 255)),
		rule.Field(&f.Body, rule.Required, rule.Between(10, 10_000)),
	)
}

type ListPosts struct {
	Search *string `json:"search"`
}

func (f *ListPosts) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Between(2, 100)),
	)
}
