package domain

import "errors"

var ErrNotFound = errors.New("post not found")

type Post struct {
	ID    uint   `db:"id" json:"id"`
	Title string `db:"title" json:"title"`
	Body  string `db:"body" json:"body"`
}

type PostUpdate struct {
	ID    uint    `db:"id"`
	Title *string `db:"title"`
	Body  *string `db:"body"`
}
