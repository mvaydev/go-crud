package service

import (
	"context"
	"fmt"

	"github.com/mvaydev/go-crud/internal/domain"
)

type postRepository interface {
	List(context.Context) ([]domain.Post, error)
}

type PostService struct {
	repository postRepository
}

func NewPostService(repository postRepository) *PostService {
	return &PostService{repository: repository}
}

func (s *PostService) GetAll(ctx context.Context) ([]domain.Post, error) {
	posts, err := s.repository.List(ctx)

	if err != nil {
		return posts, fmt.Errorf("get all posts: %w", err)
	}

	return posts, nil
}
