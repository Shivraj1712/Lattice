package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"

	mocks "github.com/Shivraj1712/Lattice.git/internal/mock"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthorize(t *testing.T) {
	t.Run("missing access token cookie returns 401", func(t *testing.T) {
		jwtMock := mocks.NewJWTInterface(t)
		app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
		app.Get("/protected", Authorize(jwtMock), func(c fiber.Ctx) error {
			return c.SendStatus(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("invalid access token returns 401", func(t *testing.T) {
		jwtMock := mocks.NewJWTInterface(t)
		jwtMock.EXPECT().VerifyAccessToken("bad-token").Return(uuid.Nil, "", fiber.ErrUnauthorized).Once()

		app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
		app.Get("/protected", Authorize(jwtMock), func(c fiber.Ctx) error {
			return c.SendStatus(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.AddCookie(&http.Cookie{Name: "lattice_access_token", Value: "bad-token"})
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("valid access token sets user_id and role in locals", func(t *testing.T) {
		userID := uuid.New()
		jwtMock := mocks.NewJWTInterface(t)
		jwtMock.EXPECT().VerifyAccessToken("valid-token").Return(userID, "user", nil).Once()

		app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
		app.Get("/protected", Authorize(jwtMock), func(c fiber.Ctx) error {
			assert.Equal(t, userID, c.Locals("user_id"))
			assert.Equal(t, "user", c.Locals("role"))
			return c.SendStatus(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.AddCookie(&http.Cookie{Name: "lattice_access_token", Value: "valid-token"})
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

