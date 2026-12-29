package middlewares

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func RequestLogger() fiber.Handler {
	return func(c fiber.Ctx) error {
		requestID := requestid.FromContext(c)
		start := time.Now()
		err := c.Next()
		code := c.Response().StatusCode()

		if err != nil {
			var fe *fiber.Error
			if errors.As(err, &fe) {
				code = fe.Code
			} else {
				code = http.StatusInternalServerError
			}
		}

		slog.Info("request log",
			"request_id", requestID,
			"status", code,
			"ip", c.IP(),
			"method", c.Method(),
			"path", c.Path(),
			"latency", time.Since(start).String(),
		)
		return err
	}
}
