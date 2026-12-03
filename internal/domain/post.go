package domain

import "errors"

var ErrNotFound = errors.New("post not found")

type Post struct {
	Id    int    `db:"id"`
	Title string `db:"title"`
	Body  string `db:"body"`
}
