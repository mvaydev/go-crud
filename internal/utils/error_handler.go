package utils

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

func NewJSONErrorHandler(logger *zap.Logger) func(fiber.Ctx, error) error {
	return func(ctx fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		message := "Internal Server Error"

		var e *fiber.Error
		if errors.As(err, &e) && e != nil {
			code = e.Code
			message = e.Message
		} else {
			logger.Error(
				"unhandled error",
				zap.String("path", ctx.Path()),
				zap.String("method", ctx.Method()),
				zap.Error(err),
			)
		}

		return ctx.Status(code).JSON(fiber.Map{
			"error": message,
		})
	}
}
