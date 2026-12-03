package dto

import "github.com/mvaydev/go-crud/internal/domain"

type CreatePostDTO struct {
	Title string `json:"title" validate:"required,min=1,max=200"`
	Body  string `json:"body" validate:"required,min=1,max=2500"`
}

type UpdatePostDTO struct {
	ID    uint    `uri:"id"`
	Title *string `json:"title" validate:"omitempty,min=1,max=200"`
	Body  *string `json:"body" validate:"omitempty,min=1,max=2500"`
}

func (d *CreatePostDTO) ToDomain() domain.Post {
	return domain.Post{
		Title: d.Title,
		Body:  d.Body,
	}
}

func (d *UpdatePostDTO) ToDomain() domain.PostUpdate {
	return domain.PostUpdate{
		ID:    d.ID,
		Title: d.Title,
		Body:  d.Body,
	}
}
