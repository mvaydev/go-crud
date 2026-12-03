package domain

import "errors"

var ErrNotFound = errors.New("post not found")

type Post struct {
	Id    int    `db:"id" json:"id"`
	Title string `db:"title" json:"title"`
	Body  string `db:"body" json:"body"`
}
