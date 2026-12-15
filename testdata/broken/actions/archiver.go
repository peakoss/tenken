package actions

import (
	"context"

	"app/models"
)

// Archiver is an action in disguise: a type with a method that does the work.
type Archiver struct {
	Post *models.Post
}

func (a Archiver) Handle(ctx context.Context) error {
	return nil
}

// Label takes no context, so it is not an action in disguise.
func (a Archiver) Label() string {
	return "archive"
}

// Restorer keeps its context in the struct.
type Restorer struct {
	ctx context.Context
}

// Execute is an action all the same.
func (r Restorer) Execute() error {
	return nil
}
