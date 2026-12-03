package dto

import "github.com/mvaydev/go-crud/internal/domain"

type CreatePostDTO struct {
	Title string `json:"title" validate:"required,max=200"`
	Body  string `json:"body" validate:"required,max=2500"`
}

func (d *CreatePostDTO) ToDomain() domain.Post {
	return domain.Post{
		Title: d.Title,
		Body:  d.Body,
	}
}
