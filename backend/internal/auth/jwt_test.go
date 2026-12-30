package auth

import (
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthManager_GenerateAndVerifyAccessToken(t *testing.T) {
	mgr := NewAuthManager("access-secret-key-at-least-32-chars!!", "refresh-secret-key-at-least-32-chars!", 15*time.Minute, 24*time.Hour)
	userID := uuid.New()

	tokenStr, expiresAt, err := mgr.GenerateAccessToken(userID, "admin")
	require.NoError(t, err)
	assert.NotEmpty(t, tokenStr)
	assert.WithinDuration(t, time.Now().Add(15*time.Minute), expiresAt, 5*time.Second)

	gotID, gotRole, err := mgr.VerifyAccessToken(tokenStr)
	require.NoError(t, err)
	assert.Equal(t, userID, gotID)
	assert.Equal(t, "admin", gotRole)
}

func TestAuthManager_VerifyAccessToken_InvalidCases(t *testing.T) {
	mgr := NewAuthManager("access-secret-key-at-least-32-chars!!", "refresh-secret-key-at-least-32-chars!", 15*time.Minute, 24*time.Hour)
	otherMgr := NewAuthManager("different-secret-key-at-least-32-chr!", "refresh-secret-key-at-least-32-chars!", 15*time.Minute, 24*time.Hour)

	validToken, _, err := mgr.GenerateAccessToken(uuid.New(), "user")
	require.NoError(t, err)

	wrongSecretToken, _, err := otherMgr.GenerateAccessToken(uuid.New(), "user")
	require.NoError(t, err)

	expiredMgr := NewAuthManager("access-secret-key-at-least-32-chars!!", "refresh-secret-key-at-least-32-chars!", -1*time.Minute, 24*time.Hour)
	expiredToken, _, err := expiredMgr.GenerateAccessToken(uuid.New(), "user")
	require.NoError(t, err)

	wrongIssuerClaims := AccessToken{
		UserID: uuid.NewString(),
		Role:   "user",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "other-issuer",
			Subject:   uuid.NewString(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)),
		},
	}
	wrongIssuerToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, wrongIssuerClaims).SignedString([]byte("access-secret-key-at-least-32-chars!!"))
	require.NoError(t, err)

	badSubjectClaims := AccessToken{
		UserID: "not-a-uuid",
		Role:   "user",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "Lattice v2.0 API",
			Subject:   "not-a-uuid",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)),
		},
	}
	badSubjectToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, badSubjectClaims).SignedString([]byte("access-secret-key-at-least-32-chars!!"))
	require.NoError(t, err)

	tests := []struct {
		name  string
		token string
	}{
		{name: "empty token", token: ""},
		{name: "malformed token", token: "not.a.jwt"},
		{name: "tampered token", token: validToken + "x"},
		{name: "wrong signing secret", token: wrongSecretToken},
		{name: "expired token", token: expiredToken},
		{name: "wrong issuer", token: wrongIssuerToken},
		{name: "non-uuid subject", token: badSubjectToken},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			id, role, err := mgr.VerifyAccessToken(tc.token)
			assert.Equal(t, uuid.Nil, id)
			assert.Empty(t, role)
			assert.ErrorIs(t, err, fiber.ErrUnauthorized)
		})
	}
}

func TestAuthManager_GenerateRefreshTokenAndHashToken(t *testing.T) {
	mgr := NewAuthManager("access-secret-key-at-least-32-chars!!", "refresh-secret-key-at-least-32-chars!", 15*time.Minute, 24*time.Hour)

	tok1, exp1 := mgr.GenerateRefreshToken()
	tok2, _ := mgr.GenerateRefreshToken()

	assert.NotEmpty(t, tok1)
	assert.NotEqual(t, tok1, tok2)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), exp1, 5*time.Second)

	h1 := HashToken(tok1)
	h2 := HashToken(tok1)
	assert.Len(t, h1, 64)
	assert.Equal(t, h1, h2)
	assert.NotEqual(t, tok1, h1)
	assert.NotEqual(t, h1, HashToken(tok2))
}

