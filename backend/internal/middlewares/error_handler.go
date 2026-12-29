package middlewares

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func ErrorHandler(c fiber.Ctx, err error) error {
	requestID := requestid.FromContext(c)
	code := fiber.StatusInternalServerError
	message := "internal server error"
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
		message = fe.Message
	}
	if code >= fiber.StatusInternalServerError {
		slog.Error("request error",
			"request_id", requestID,
			"status", code,
			"error", err,
			"message", message,
			"method", c.Method(),
			"path", c.Path(),
		)
		message = "internal server error"
	}
	return c.Status(code).JSON(fiber.Map{
		"success":    false,
		"message":    message,
		"request_id": requestID,
	})
}
