package models

// Tag is a model whose table no migration creates.
type Tag struct {
	ID int64
}

// Archive reads the table of the posts.
type Archive struct {
	ID int64
}

func (Archive) TableName() string { return "posts" }
