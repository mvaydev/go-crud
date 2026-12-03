package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/mvaydev/go-crud/internal/domain"
)

type postRepository interface {
	List(ctx context.Context) ([]domain.Post, error)
	Find(ctx context.Context, post uint) (domain.Post, error)
	Insert(ctx context.Context, post domain.Post) error
	Delete(ctx context.Context, id uint) error
	Update(ctx context.Context, post domain.PostUpdate) error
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

func (s *PostService) GetByID(ctx context.Context, id uint) (domain.Post, error) {
	post, err := s.repository.Find(ctx, id)

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return post, domain.ErrNotFound
		}
		return post, fmt.Errorf("get post by id: %w", err)
	}

	return post, nil
}

func (s *PostService) Create(ctx context.Context, post domain.Post) error {
	err := s.repository.Insert(ctx, post)

	if err != nil {
		return fmt.Errorf("create post: %w", err)
	}

	return nil
}

func (s *PostService) Delete(ctx context.Context, id uint) error {
	err := s.repository.Delete(ctx, id)

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrNotFound
		}
		return fmt.Errorf("delete post by id: %w", err)
	}

	return nil
}

func (s *PostService) Update(ctx context.Context, post domain.PostUpdate) error {
	err := s.repository.Update(ctx, post)

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrNotFound
		}
		return fmt.Errorf("update post: %w", err)
	}

	return nil
}
