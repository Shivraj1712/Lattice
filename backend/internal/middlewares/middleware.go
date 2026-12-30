package middlewares

import (
	"github.com/Shivraj1712/Lattice.git/internal/config"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func RegisterMiddlewares(app *fiber.App, cfg *config.Config) {
	app.Use(requestid.New())
	app.Use(Recover())
	app.Use(RequestLogger())
	app.Use(CORS(cfg))
	app.Use(Helmet())
	app.Use(RateLimiter())
	app.Use(CSRF(cfg))
}
