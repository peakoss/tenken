package policies

import (
	"go.laravel.com/auth"

	"app/database/seeders"
	"app/models"
)

// CanComment returns a bool instead of an ability.
func CanComment(user *models.User, post *models.Post) bool {
	return user.ID == post.UserID
}

// CheckComment returns two results.
func CheckComment(user *models.User) (bool, error) {
	return true, nil
}

// Reset returns nothing, and it imports the seeders.
func Reset() {
	_ = seeders.All
}

// Abilities is an alias of an ability.
type Abilities = auth.Ability[models.User]

// CreateComment returns an ability through its alias.
func CreateComment() Abilities {
	return nil
}
