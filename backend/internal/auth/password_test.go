package auth

import (
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("strong-password-123")
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, "strong-password-123", hash)

	ok, err := VerifyPassword("strong-password-123", hash)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = VerifyPassword("wrong-password", hash)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestVerifyPassword_InvalidHash(t *testing.T) {
	ok, err := VerifyPassword("password", "not-a-valid-bcrypt-hash")
	assert.False(t, ok)
	assert.ErrorIs(t, err, fiber.ErrInternalServerError)
}

