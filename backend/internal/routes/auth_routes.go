package routes

import (
	"github.com/Shivraj1712/Lattice.git/internal/auth"
	"github.com/Shivraj1712/Lattice.git/internal/config"
	"github.com/Shivraj1712/Lattice.git/internal/handler"
	"github.com/Shivraj1712/Lattice.git/internal/middlewares"
	"github.com/Shivraj1712/Lattice.git/internal/repository"
	"github.com/Shivraj1712/Lattice.git/internal/service"
	"github.com/Shivraj1712/Lattice.git/internal/validator"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
)

func AuthRoutes(app *fiber.App, cfg *config.Config, db *pgxpool.Pool) {
	tokenInterface := auth.NewAuthManager(cfg.Auth.AccessSecret, cfg.Auth.RefreshSecret, cfg.Auth.AccessTokenTTL, cfg.Auth.RefreshTokenTTL)
	authRepoInterface := repository.NewAuthRepository(db)
	authServiceInterface := service.NewAuthService(authRepoInterface, &tokenInterface)
	authValidator := validator.NewValidator()
	authHandler := handler.NewAuthHandler(authServiceInterface, authValidator, cfg)
	authGroup := app.Group("/api/v2/auth")
	authGroup.Post("/login", authHandler.Login)
	authGroup.Post("/signup", authHandler.Signup)
	authGroup.Get("/:provider", authHandler.OAuthBegin)
	authGroup.Get("/:provider/callback", authHandler.OAuthCallback)
	authGroup.Post("/refresh", authHandler.Refresh)
	authGroup.Post("/logout", middlewares.Authorize(&tokenInterface), authHandler.Logout)
}
