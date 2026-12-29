package middlewares

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

func RateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        100,
		Expiration: 1 * time.Minute,
		Next: func(c fiber.Ctx) bool {
			return c.Path() == "/healthz"
		},
		LimitReached: func(c fiber.Ctx) error {
			return fiber.NewError(http.StatusTooManyRequests, "too many request! try again later")
		},
	})
}
