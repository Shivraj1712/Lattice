package middlewares

import (
	"time"

	"github.com/Shivraj1712/Lattice.git/internal/config"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/csrf"
)

func CSRF(cfg *config.Config) fiber.Handler {
	sameSite := "Lax"
	if cfg.AppEnv == "PRODUCTION" {
		sameSite = "None"
	}
	return csrf.New(csrf.Config{
		CookieName:     "csrf_token_lattice",
		CookieSameSite: sameSite,
		CookiePath:     "/",
		CookieSecure:   cfg.AppEnv == "PRODUCTION",
		CookieHTTPOnly: false,
		TrustedOrigins: []string{cfg.HTTP.HTTPFrontendOrigin},
		SingleUseToken: false,
		IdleTimeout:    24 * time.Hour,
		Extractor:      extractors.FromHeader("X-CSRF-Token"),
		Next: func(c fiber.Ctx) bool {
			path := c.Path()
			return path == "/healthz" ||
				path == "/api/v2/auth/signup" ||
				path == "/api/v2/auth/login" ||
				path == "/api/v2/auth/google" ||
				path == "/api/v2/auth/google/callback"
		},
		ErrorHandler: func(c fiber.Ctx, err error) error {
			return fiber.NewError(fiber.StatusForbidden, "invalid or missing csrf token")
		},
	})
}
