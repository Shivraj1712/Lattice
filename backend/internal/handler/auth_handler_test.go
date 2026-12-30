package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Shivraj1712/Lattice.git/internal/config"
	"github.com/Shivraj1712/Lattice.git/internal/middlewares"
	mocks "github.com/Shivraj1712/Lattice.git/internal/mock"
	"github.com/Shivraj1712/Lattice.git/internal/validator"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newTestAuthApp(svc *mocks.AuthServiceInterface, appEnv string) *fiber.App {
	cfg := &config.Config{
		AppEnv: appEnv,
		HTTP: config.HTTPConfig{
			HTTPFrontendOrigin: "http://localhost:5173",
		},
	}
	h := NewAuthHandler(svc, validator.NewValidator(), cfg)
	app := fiber.New(fiber.Config{
		ErrorHandler: middlewares.ErrorHandler,
	})
	app.Post("/api/v2/auth/signup", h.Signup)
	app.Post("/api/v2/auth/login", h.Login)
	app.Post("/api/v2/auth/refresh", h.Refresh)
	app.Post("/api/v2/auth/logout", h.Logout)
	app.Get("/api/v2/auth/:provider", h.OAuthBegin)
	app.Get("/api/v2/auth/:provider/callback", h.OAuthCallback)
	return app
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestAuthHandler_Signup(t *testing.T) {
	t.Run("success trims name, sets HttpOnly cookies, and returns 201", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		accessExp := time.Now().Add(15 * time.Minute)
		refreshExp := time.Now().Add(24 * time.Hour)
		svc.EXPECT().Signup(mock.Anything, "alice@example.com", "password123", "Alice").
			Return("access-tok", accessExp, "refresh-tok", refreshExp, nil).Once()

		app := newTestAuthApp(svc, "DEVELOPMENT")
		body, _ := json.Marshal(map[string]string{
			"name":     "  Alice  ",
			"email":    "alice@example.com",
			"password": "password123",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/signup", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		accessCookie := findCookie(resp.Cookies(), "lattice_access_token")
		refreshCookie := findCookie(resp.Cookies(), "lattice_refresh_token")
		require.NotNil(t, accessCookie)
		require.NotNil(t, refreshCookie)
		assert.Equal(t, "access-tok", accessCookie.Value)
		assert.Equal(t, "refresh-tok", refreshCookie.Value)
		assert.True(t, accessCookie.HttpOnly)
		assert.True(t, refreshCookie.HttpOnly)
		assert.False(t, accessCookie.Secure)
		assert.Equal(t, http.SameSiteLaxMode, accessCookie.SameSite)
	})

	t.Run("production sets Secure and SameSite=None cookies", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		accessExp := time.Now().Add(15 * time.Minute)
		refreshExp := time.Now().Add(24 * time.Hour)
		svc.EXPECT().Signup(mock.Anything, "alice@example.com", "password123", "Alice").
			Return("access-tok", accessExp, "refresh-tok", refreshExp, nil).Once()

		app := newTestAuthApp(svc, "PRODUCTION")
		body, _ := json.Marshal(map[string]string{
			"name":     "Alice",
			"email":    "alice@example.com",
			"password": "password123",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/signup", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		accessCookie := findCookie(resp.Cookies(), "lattice_access_token")
		require.NotNil(t, accessCookie)
		assert.True(t, accessCookie.Secure)
		assert.Equal(t, http.SameSiteNoneMode, accessCookie.SameSite)
	})

	t.Run("validation failure returns 400", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		app := newTestAuthApp(svc, "DEVELOPMENT")

		body, _ := json.Marshal(map[string]string{
			"name":     "A",
			"email":    "not-an-email",
			"password": "short",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/signup", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("duplicate email returns 409", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		svc.EXPECT().Signup(mock.Anything, "alice@example.com", "password123", "Alice").
			Return("", time.Time{}, "", time.Time{}, fiber.ErrConflict).Once()

		app := newTestAuthApp(svc, "DEVELOPMENT")
		body, _ := json.Marshal(map[string]string{
			"name":     "Alice",
			"email":    "alice@example.com",
			"password": "password123",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/signup", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusConflict, resp.StatusCode)
	})
}

func TestAuthHandler_Login(t *testing.T) {
	t.Run("success returns 200 and sets cookies", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		accessExp := time.Now().Add(15 * time.Minute)
		refreshExp := time.Now().Add(24 * time.Hour)
		svc.EXPECT().Login(mock.Anything, "alice@example.com", "password123").
			Return("access-tok", accessExp, "refresh-tok", refreshExp, nil).Once()

		app := newTestAuthApp(svc, "DEVELOPMENT")
		body, _ := json.Marshal(map[string]string{
			"email":    "alice@example.com",
			"password": "password123",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.NotNil(t, findCookie(resp.Cookies(), "lattice_access_token"))
		assert.NotNil(t, findCookie(resp.Cookies(), "lattice_refresh_token"))
	})

	t.Run("invalid credentials return 401", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		svc.EXPECT().Login(mock.Anything, "alice@example.com", "password123").
			Return("", time.Time{}, "", time.Time{}, fiber.ErrUnauthorized).Once()

		app := newTestAuthApp(svc, "DEVELOPMENT")
		body, _ := json.Marshal(map[string]string{
			"email":    "alice@example.com",
			"password": "password123",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/login", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}

func TestAuthHandler_Refresh(t *testing.T) {
	t.Run("missing refresh cookie returns 401", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		app := newTestAuthApp(svc, "DEVELOPMENT")

		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/refresh", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("valid refresh cookie sets new access token cookie", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		accessExp := time.Now().Add(15 * time.Minute)
		svc.EXPECT().Refresh(mock.Anything, "refresh-tok").
			Return("new-access-tok", accessExp, nil).Once()

		app := newTestAuthApp(svc, "DEVELOPMENT")
		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/refresh", nil)
		req.AddCookie(&http.Cookie{Name: "lattice_refresh_token", Value: "refresh-tok"})

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		accessCookie := findCookie(resp.Cookies(), "lattice_access_token")
		require.NotNil(t, accessCookie)
		assert.Equal(t, "new-access-tok", accessCookie.Value)
		assert.True(t, accessCookie.HttpOnly)
	})
}

func TestAuthHandler_Logout(t *testing.T) {
	t.Run("revokes refresh token and clears cookies", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		svc.EXPECT().Logout(mock.Anything, "refresh-tok").Return(nil).Once()

		app := newTestAuthApp(svc, "DEVELOPMENT")
		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/logout", nil)
		req.AddCookie(&http.Cookie{Name: "lattice_refresh_token", Value: "refresh-tok"})

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		accessCookie := findCookie(resp.Cookies(), "lattice_access_token")
		refreshCookie := findCookie(resp.Cookies(), "lattice_refresh_token")
		require.NotNil(t, accessCookie)
		require.NotNil(t, refreshCookie)
		assert.Equal(t, -1, accessCookie.MaxAge)
		assert.Equal(t, -1, refreshCookie.MaxAge)
	})

	t.Run("missing refresh cookie still clears cookies and returns 200", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		app := newTestAuthApp(svc, "DEVELOPMENT")

		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/logout", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		accessCookie := findCookie(resp.Cookies(), "lattice_access_token")
		refreshCookie := findCookie(resp.Cookies(), "lattice_refresh_token")
		require.NotNil(t, accessCookie)
		require.NotNil(t, refreshCookie)
		assert.Equal(t, -1, accessCookie.MaxAge)
		assert.Equal(t, -1, refreshCookie.MaxAge)
	})

	t.Run("already revoked token returning ErrNotFound still clears cookies and returns 200", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		svc.EXPECT().Logout(mock.Anything, "stale-tok").Return(fiber.ErrNotFound).Once()

		app := newTestAuthApp(svc, "DEVELOPMENT")
		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/logout", nil)
		req.AddCookie(&http.Cookie{Name: "lattice_refresh_token", Value: "stale-tok"})

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		accessCookie := findCookie(resp.Cookies(), "lattice_access_token")
		refreshCookie := findCookie(resp.Cookies(), "lattice_refresh_token")
		require.NotNil(t, accessCookie)
		require.NotNil(t, refreshCookie)
		assert.Equal(t, -1, accessCookie.MaxAge)
		assert.Equal(t, -1, refreshCookie.MaxAge)
	})

	t.Run("unexpected logout failure propagates 500", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		svc.EXPECT().Logout(mock.Anything, "refresh-tok").Return(fiber.ErrInternalServerError).Once()

		app := newTestAuthApp(svc, "DEVELOPMENT")
		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/logout", nil)
		req.AddCookie(&http.Cookie{Name: "lattice_refresh_token", Value: "refresh-tok"})

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

func TestAuthHandler_OAuthErrors(t *testing.T) {
	t.Run("OAuthBegin returns 400 when state query param is supplied", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		app := newTestAuthApp(svc, "DEVELOPMENT")

		req := httptest.NewRequest(http.MethodGet, "/api/v2/auth/google?state=client-supplied", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		var errBody map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&errBody))
		assert.Equal(t, false, errBody["success"])
		assert.Equal(t, "Bad Request", errBody["message"])
	})

	t.Run("OAuthBegin returns 400 when provider is not configured", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		app := newTestAuthApp(svc, "DEVELOPMENT")

		req := httptest.NewRequest(http.MethodGet, "/api/v2/auth/unknown", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("OAuthCallback returns 401 when oauth session/state is missing", func(t *testing.T) {
		svc := mocks.NewAuthServiceInterface(t)
		app := newTestAuthApp(svc, "DEVELOPMENT")

		req := httptest.NewRequest(http.MethodGet, "/api/v2/auth/google/callback?code=fake&state=bad", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}
