package models

import (
	"go.laravel.com/crypt"

	"app/services"
)

// Integration holds secrets, some of them sent in its JSON, and a client of
// the services, which models may not import.
type Integration struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	APIToken     string
	ClientSecret string                   `json:"-"`
	Notes        *crypt.Encrypted[string] `json:"notes"`
	Settings     *crypt.Encrypted[string] `json:"-"`
	Tokenizer    string                   `json:"tokenizer"`

	Client *services.Services `json:"-"`
}
