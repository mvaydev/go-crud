package handler

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/mvaydev/go-crud/internal/domain"
	"github.com/mvaydev/go-crud/internal/dto"
)

type postService interface {
	GetAll(context.Context) ([]domain.Post, error)
	GetByID(context.Context, uint) (domain.Post, error)
	Create(context.Context, domain.Post) error
}

type PostHandler struct {
	service postService
}

func NewPostHandler(service postService) *PostHandler {
	return &PostHandler{service: service}
}

func (h *PostHandler) HandleGetAll(c fiber.Ctx) error {
	posts, err := h.service.GetAll(c.Context())

	if err != nil {
		return fmt.Errorf("fetching all posts: %w", err)
	}

	return c.JSON(posts)
}

func (h *PostHandler) HandleGetByID(c fiber.Ctx) error {
	param := struct {
		ID uint `uri:"id"`
	}{}

	if err := c.Bind().URI(&param); err != nil {
		return c.Error(fiber.StatusBadRequest, "Wrong ID")
	}

	post, err := h.service.GetByID(c.Context(), param.ID)

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return c.Error(fiber.StatusNotFound, domain.ErrNotFound.Error())
		}

		return err
	}

	return c.JSON(post)
}

func (h *PostHandler) HandleCreatePost(c fiber.Ctx) error {
	post := dto.CreatePostDTO{}

	if err := c.Bind().Body(&post); err != nil {
		var validationErrors validator.ValidationErrors
		if errors.As(err, &validationErrors) {
			out := make([]fiber.Map, 0, len(validationErrors))
			for _, e := range validationErrors {
				out = append(out, fiber.Map{
					"field": e.Field(),
					"rule":  e.Tag(),
				})
			}
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"errors": out})
		}
		return err
	}

	if err := h.service.Create(c.Context(), post.ToDomain()); err != nil {
		return c.Error(fiber.StatusInternalServerError, "error creating post")
	}

	return c.SendStatus(fiber.StatusCreated)
}
