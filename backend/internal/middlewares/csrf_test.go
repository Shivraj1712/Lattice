package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Shivraj1712/Lattice.git/internal/config"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/csrf"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCSRFTestApp(appEnv string) *fiber.App {
	cfg := &config.Config{
		AppEnv: appEnv,
		HTTP: config.HTTPConfig{
			HTTPFrontendOrigin: "http://localhost:5173",
		},
	}
	app := fiber.New(fiber.Config{
		ErrorHandler: ErrorHandler,
	})
	app.Use(CSRF(cfg))

	okHandler := func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	}
	app.Get("/csrf", func(c fiber.Ctx) error {
		return c.Status(http.StatusOK).JSON(fiber.Map{"csrf_token": csrf.TokenFromContext(c)})
	})
	app.Post("/healthz", okHandler)
	app.Post("/api/v2/auth/login", okHandler)
	app.Post("/api/v2/auth/signup", okHandler)
	app.Post("/api/v2/auth/google", okHandler)
	app.Post("/api/v2/auth/google/callback", okHandler)
	app.Post("/api/v2/auth/refresh", okHandler)
	app.Post("/api/v2/auth/logout", okHandler)
	app.Post("/api/v2/projects", okHandler)
	return app
}

func TestCSRF_SkipsHealthzAndPublicAuthRoutes(t *testing.T) {
	app := newCSRFTestApp("DEVELOPMENT")

	paths := []string{
		"/healthz",
		"/api/v2/auth/login",
		"/api/v2/auth/signup",
		"/api/v2/auth/google",
		"/api/v2/auth/google/callback",
	}

	for _, p := range paths {
		t.Run(p, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, p, nil)
			resp, err := app.Test(req)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
		})
	}
}

func TestCSRF_ProtectsCookieAuthAndOtherPostRoutes(t *testing.T) {
	app := newCSRFTestApp("DEVELOPMENT")

	protectedPaths := []string{
		"/api/v2/auth/refresh",
		"/api/v2/auth/logout",
		"/api/v2/projects",
	}

	for _, p := range protectedPaths {
		t.Run("rejects missing token on "+p, func(t *testing.T) {
			reqMissing := httptest.NewRequest(http.MethodPost, p, nil)
			respMissing, err := app.Test(reqMissing)
			require.NoError(t, err)
			assert.Equal(t, http.StatusForbidden, respMissing.StatusCode)
		})
	}

	getReq := httptest.NewRequest(http.MethodGet, "/csrf", nil)
	getResp, err := app.Test(getReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, getResp.StatusCode)

	var csrfCookie *http.Cookie
	for _, c := range getResp.Cookies() {
		if c.Name == "csrf_token_lattice" {
			csrfCookie = c
			break
		}
	}
	require.NotNil(t, csrfCookie)
	assert.False(t, csrfCookie.HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, csrfCookie.SameSite)
	assert.False(t, csrfCookie.Secure)

	for _, p := range protectedPaths {
		t.Run("allows valid token on "+p, func(t *testing.T) {
			postReq := httptest.NewRequest(http.MethodPost, p, nil)
			postReq.AddCookie(csrfCookie)
			postReq.Header.Set("X-CSRF-Token", csrfCookie.Value)
			postReq.Header.Set("Origin", "http://localhost:5173")

			postResp, err := app.Test(postReq)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, postResp.StatusCode)
		})
	}
}

func TestCSRF_ProductionCookieFlags(t *testing.T) {
	app := newCSRFTestApp("PRODUCTION")

	req := httptest.NewRequest(http.MethodGet, "/csrf", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var csrfCookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == "csrf_token_lattice" {
			csrfCookie = c
			break
		}
	}
	require.NotNil(t, csrfCookie)
	assert.True(t, csrfCookie.Secure)
	assert.Equal(t, http.SameSiteNoneMode, csrfCookie.SameSite)
}
