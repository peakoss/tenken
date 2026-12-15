package actions

import (
	"context"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/forms"
	"app/models"
)

func CreateUser(ctx context.Context, form forms.StoreUser) (models.User, error) {
	password, err := hash.Make(ctx, form.Password)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: password}
	if err := model.Create(ctx, &user); err != nil {
		return models.User{}, err
	}

	return user, nil
}
