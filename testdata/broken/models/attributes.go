package models

// PostAttributes holds columns of a post without an ID, so it is no model.
type PostAttributes struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}
