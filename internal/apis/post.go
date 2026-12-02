package apis

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/mvaydev/go-crud/internal/domain"
	"go.uber.org/zap"
)

type postService interface {
	GetAll(context.Context) ([]domain.Post, error)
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
