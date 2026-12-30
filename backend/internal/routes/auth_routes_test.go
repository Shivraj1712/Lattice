package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Shivraj1712/Lattice.git/internal/config"
	"github.com/Shivraj1712/Lattice.git/internal/middlewares"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/csrf"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthRoutes_RegistersEndpointsAndAuthorizeLogout(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler})
	cfg := &config.Config{
		AppEnv: "DEVELOPMENT",
		Auth: config.AuthConfig{
			AccessSecret:    "access-secret-key-at-least-32-chars!!",
			RefreshSecret:   "refresh-secret-key-at-least-32-chars!",
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: 24 * time.Hour,
		},
	}

	AuthRoutes(app, cfg, nil)

	expected := map[string]string{
		http.MethodPost + " /api/v2/auth/login":             "/api/v2/auth/login",
		http.MethodPost + " /api/v2/auth/signup":            "/api/v2/auth/signup",
		http.MethodGet + " /api/v2/auth/:provider":          "/api/v2/auth/:provider",
		http.MethodGet + " /api/v2/auth/:provider/callback": "/api/v2/auth/:provider/callback",
		http.MethodPost + " /api/v2/auth/refresh":           "/api/v2/auth/refresh",
		http.MethodPost + " /api/v2/auth/logout":            "/api/v2/auth/logout",
	}

	found := make(map[string]bool)
	for _, r := range app.GetRoutes() {
		key := r.Method + " " + r.Path
		if _, ok := expected[key]; ok {
			found[key] = true
		}
	}
	for key := range expected {
		assert.True(t, found[key], "expected route %s to be registered", key)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/logout", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthRoutes_CSRFEnforcementOnSignupAndLogin(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler})
	cfg := &config.Config{
		AppEnv: "DEVELOPMENT",
		HTTP: config.HTTPConfig{
			HTTPFrontendOrigin: "http://localhost:5173",
		},
		Auth: config.AuthConfig{
			AccessSecret:    "access-secret-key-at-least-32-chars!!",
			RefreshSecret:   "refresh-secret-key-at-least-32-chars!",
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: 24 * time.Hour,
		},
	}

	app.Use(middlewares.CSRF(cfg))
	app.Get("/csrf", func(c fiber.Ctx) error {
		return c.Status(http.StatusOK).JSON(fiber.Map{"csrf_token": csrf.TokenFromContext(c)})
	})
	AuthRoutes(app, cfg, nil)

	for _, path := range []string{"/api/v2/auth/signup", "/api/v2/auth/login"} {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	}

	csrfReq := httptest.NewRequest(http.MethodGet, "/csrf", nil)
	csrfResp, err := app.Test(csrfReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, csrfResp.StatusCode)

	var csrfCookie *http.Cookie
	for _, c := range csrfResp.Cookies() {
		if c.Name == "csrf_token_lattice" {
			csrfCookie = c
			break
		}
	}
	require.NotNil(t, csrfCookie)

	for _, path := range []string{"/api/v2/auth/signup", "/api/v2/auth/login"} {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.AddCookie(csrfCookie)
		req.Header.Set("X-CSRF-Token", csrfCookie.Value)
		req.Header.Set("Origin", "http://localhost:5173")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	}
}
