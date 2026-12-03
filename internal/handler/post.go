package handler

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/mvaydev/go-crud/internal/domain"
	"github.com/mvaydev/go-crud/internal/dto"
	"github.com/mvaydev/go-crud/internal/util"
)

type postService interface {
	GetAll(ctx context.Context) ([]domain.Post, error)
	GetByID(ctx context.Context, id uint) (domain.Post, error)
	Create(ctx context.Context, post domain.Post) error
	Delete(ctx context.Context, id uint) error
	Update(ctx context.Context, post domain.PostUpdate) error
}

type PostHandler struct {
	service postService
}

func NewPost(service postService) *PostHandler {
	return &PostHandler{service: service}
}

func (h *PostHandler) GetAll(c fiber.Ctx) error {
	posts, err := h.service.GetAll(c.Context())

	if err != nil {
		return fmt.Errorf("fetching all posts: %w", err)
	}

	return c.JSON(posts)
}

func (h *PostHandler) GetByID(c fiber.Ctx) error {
	id, err := util.ParseID(c)

	if err != nil {
		return err
	}

	if post, err := h.service.GetByID(c.Context(), id); err != nil {
		return fmt.Errorf("fetching post by id: %w", err)
	} else {
		return c.JSON(post)
	}
}

func (h *PostHandler) Create(c fiber.Ctx) error {
	post := dto.CreatePostDTO{}

	if err := c.Bind().Body(&post); err != nil {
		if out := util.MapValidationErrors(err); out != nil {
			return c.Status(fiber.StatusBadRequest).JSON(out)
		}
		return err
	}

	if err := h.service.Create(c.Context(), post.ToDomain()); err != nil {
		return fmt.Errorf("creating post: %w", err)
	}

	return c.SendStatus(fiber.StatusCreated)
}

func (h *PostHandler) Delete(c fiber.Ctx) error {
	id, err := util.ParseID(c)

	if err != nil {
		return err
	}

	if err := h.service.Delete(c.Context(), id); err != nil {
		return fmt.Errorf("deleting post: %w", err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *PostHandler) Update(c fiber.Ctx) error {
	post := dto.UpdatePostDTO{}
	id, err := util.ParseID(c)

	if err != nil {
		return err
	}

	if err := c.Bind().Body(&post); err != nil {
		if out := util.MapValidationErrors(err); out != nil {
			return c.Status(fiber.StatusBadRequest).JSON(out)
		}
		return err
	}

	post.ID = id
	if err := h.service.Update(c.Context(), post.ToDomain()); err != nil {
		return fmt.Errorf("updating post: %w", err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
