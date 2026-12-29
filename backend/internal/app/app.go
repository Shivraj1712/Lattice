package app

import (
	"context"
	"net/http"
	"starter/backend/internal/config"
	"starter/backend/internal/database"
	"starter/backend/internal/middlewares"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/csrf"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/gofiber/fiber/v3/middleware/static"
)

type Application struct {
	Fiber    *fiber.App
	Cfg      *config.Config
	Postgres *database.Postgres
	Redis    *database.Redis
}

func New() (*Application, error) {
	cfg, err := config.Fetch()
	if err != nil {
		return nil, err
	}
	postgres, err := database.NewPostgres(context.Background(), &cfg.Postgres)
	if err != nil {
		return nil, err
	}
	redis, err := database.NewRedis(context.Background(), &cfg.Redis)
	if err != nil {
		postgres.Close()
		return nil, err
	}
	fiberConfig := fiber.Config{
		AppName:            "Lattice API v2.0",
		BodyLimit:          cfg.HTTP.HTTPBodyLimit,
		ReadTimeout:        cfg.HTTP.HTTPReadTimeout,
		WriteTimeout:       cfg.HTTP.HTTPWriteTimeout,
		IdleTimeout:        cfg.HTTP.HTTPIdleTimeout,
		TrustProxy:         cfg.HTTP.HTTPTrustProxy,
		ProxyHeader:        fiber.HeaderXForwardedFor,
		EnableIPValidation: cfg.HTTP.HTTPIPValidation,
		TrustProxyConfig: fiber.TrustProxyConfig{
			LinkLocal: cfg.HTTP.HTTPLinkLocal,
			Private:   cfg.HTTP.HTTPPrivate,
		},
		ErrorHandler: middlewares.ErrorHandler,
	}
	app := fiber.New(fiberConfig)

	middlewares.RegisterMiddlewares(app, &cfg)
	app.Get("/healthz", func(c fiber.Ctx) error {
		return c.Status(http.StatusOK).JSON(fiber.Map{
			"success":    true,
			"message":    "Server is up and running on port : " + cfg.HTTP.HTTPPort,
			"request_id": requestid.FromContext(c),
		})
	})

	app.Get("/csrf", func(c fiber.Ctx) error {
		token := csrf.TokenFromContext(c)
		return c.Status(http.StatusOK).JSON(fiber.Map{
			"csrf_token": token,
			"success":    true,
			"request_id": requestid.FromContext(c),
		})
	})
	app.Use("/docs/*", static.New("./docs"))
	return &Application{
		Fiber:    app,
		Cfg:      &cfg,
		Postgres: postgres,
		Redis:    redis,
	}, nil
}

func (a *Application) Run() error {
	return a.Fiber.Listen(":" + a.Cfg.HTTP.HTTPPort)
}

func (a *Application) GracefulShutdown(shutdownCtx context.Context) error {
	err := a.Fiber.ShutdownWithContext(shutdownCtx)
	a.Postgres.Close()
	a.Redis.Close()
	return err
}
