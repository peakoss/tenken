package jobs

import (
	"context"

	"app/handlers/welcome"
	"app/policies"
)

// SendDigest is a job that All does not list. It imports a handler and a
// policy.
type SendDigest struct{}

func (SendDigest) Handle(ctx context.Context) error {
	_, _ = welcome.Show, policies.CreatePost

	return nil
}

func init() {}

// PruneDrafts is a job that All lists.
type PruneDrafts struct{}

func (*PruneDrafts) Handle(ctx context.Context) error {
	return nil
}

// Queue has no Handle method, so it is not a job.
type Queue string

// Handler is an interface, which nothing dispatches.
type Handler interface {
	Handle(ctx context.Context) error
}
