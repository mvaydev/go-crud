package util

import (
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

func MapValidationErrors(err error) fiber.Map {
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		out := make([]fiber.Map, 0, len(validationErrors))
		for _, e := range validationErrors {
			out = append(out, fiber.Map{
				"field": e.Field(),
				"rule":  e.Tag(),
			})
		}

		return fiber.Map{"errors": out}
	}

	return nil
}

func ParseID(c fiber.Ctx) (uint, error) {
	var param struct {
		ID uint `uri:"id"`
	}
	if err := c.Bind().URI(&param); err != nil || param.ID == 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	return param.ID, nil
}
