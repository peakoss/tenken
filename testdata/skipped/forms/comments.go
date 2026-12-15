package forms

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type StoreComment struct {
	Body string `json:"body"`
}

func (f *StoreComment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Between(2, 2_000)),
	)
}
