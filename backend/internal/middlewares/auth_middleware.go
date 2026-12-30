package middlewares

import (
	"github.com/Shivraj1712/Lattice.git/internal/auth"
	"github.com/gofiber/fiber/v3"
)

func Authorize(t auth.JWTInterface) fiber.Handler {
	return func(c fiber.Ctx) error {
		accessToken := c.Cookies("lattice_access_token", "")
		if accessToken == "" {
			return fiber.ErrUnauthorized
		}
		userID, role, err := t.VerifyAccessToken(accessToken)
		if err != nil {
			return fiber.ErrUnauthorized
		}
		c.Locals("user_id", userID)
		c.Locals("role", role)
		return c.Next()
	}
}
