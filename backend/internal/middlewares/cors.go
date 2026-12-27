package middlewares

import (
	"net/http"
	"starter/backend/internal/config"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

func CORS(cfg *config.Config) fiber.Handler {
	return cors.New(cors.Config{
		AllowOrigins:     []string{cfg.HTTP.HTTPFrontendOrigin},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Accept", "Content-Type", "X-Request-ID", "X-CSRF-Token"},
		AllowCredentials: true,
		ExposeHeaders:    []string{"X-Request-ID"},
	})
}
