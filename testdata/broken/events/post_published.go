package events

import "app/services"

// PostPublished carries the services, which events may not import.
type PostPublished struct {
	PostID   int64
	Services *services.Services
}
