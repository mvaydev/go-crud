package apis

import (
	"context"
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/mvaydev/go-crud/internal/domain"
	"go.uber.org/zap"
)

type postService interface {
	GetAll(context.Context) ([]domain.Post, error)
	GetByID(context.Context, uint) (domain.Post, error)
	Create(context.Context, domain.Post) error
}

type PostHandler struct {
	service postService
	logger  *zap.Logger
}

func NewPostHandler(service postService, logger *zap.Logger) *PostHandler {
	return &PostHandler{service: service, logger: logger}
}

func (h *PostHandler) HandleGetAll(c fiber.Ctx) error {
	posts, err := h.service.GetAll(c.Context())

	if err != nil {
		msg := "error fetching all posts"
		h.logger.Error(msg, zap.Error(err))
		return c.Error(fiber.ErrInternalServerError.Code, msg)
	}

	return c.JSON(posts)
}

func (h *PostHandler) HandleGetByID(c fiber.Ctx) error {
	param := struct {
		ID uint `uri:"id"`
	}{}

	if err := c.Bind().URI(&param); err != nil {
		return c.Error(fiber.ErrBadRequest.Code, "wrong id")
	}

	post, err := h.service.GetByID(c.Context(), param.ID)

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return c.Error(fiber.ErrNotFound.Code, domain.ErrNotFound.Error())
		}

		h.logger.Error("error get post by id", zap.Error(err))
		return c.Error(fiber.ErrInternalServerError.Code, fiber.ErrInternalServerError.Message)
	}

	return c.JSON(post)
}

func (h *PostHandler) HandleCreatePost(c fiber.Ctx) error {
	post := createPostDTO{}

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
