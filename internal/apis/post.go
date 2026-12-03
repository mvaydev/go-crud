package apis

import (
	"context"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/mvaydev/go-crud/internal/domain"
	"go.uber.org/zap"
)

type postService interface {
	GetAll(context.Context) ([]domain.Post, error)
	GetByID(context.Context, int) (domain.Post, error)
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
	errorMessage := "error fetching all posts"

	var id int
	if parsedID, err := strconv.Atoi(c.Params("id")); err != nil {
		return c.Error(fiber.ErrInternalServerError.Code, errorMessage)
	} else {
		id = parsedID
	}

	post, err := h.service.GetByID(c.Context(), id)

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return c.Error(fiber.ErrNotFound.Code, domain.ErrNotFound.Error())
		}

		h.logger.Error(errorMessage, zap.Error(err))
		return c.Error(fiber.ErrInternalServerError.Code, errorMessage)
	}

	return c.JSON(post)
}
