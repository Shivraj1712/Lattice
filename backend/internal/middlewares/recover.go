package middlewares

import (
	"log/slog"
	"runtime/debug"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func Recover() fiber.Handler {
	return recover.New(recover.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(c fiber.Ctx, e any) {
			slog.Error("panic occured",
				"request_id", requestid.FromContext(c),
				"status", c.Response().StatusCode(),
				"path", c.Path(),
				"method", c.Method(),
				"panic", e,
				"stack", string(debug.Stack()),
			)
		},
	})
}
