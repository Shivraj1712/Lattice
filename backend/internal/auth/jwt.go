package auth

import (
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTInterface interface {
	GenerateAccessToken(userID uuid.UUID, role string) (string, time.Time, error)
	VerifyAccessToken(tokenStr string) (uuid.UUID, string, error)
	GenerateRefreshToken() (string, time.Time)
}

type AccessToken struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type AuthManager struct {
	accessSecret    string
	refreshSecret   string
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

func NewAuthManager(as, rs string, attl, rttl time.Duration) AuthManager {
	return AuthManager{
		accessSecret:    as,
		refreshSecret:   rs,
		accessTokenTTL:  attl,
		refreshTokenTTL: rttl,
	}
}

func (a *AuthManager) GenerateAccessToken(userID uuid.UUID, role string) (string, time.Time, error) {
	now := time.Now()
	expires_at := now.Add(a.accessTokenTTL)
	claims := AccessToken{
		UserID: userID.String(),
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "Lattice v2.0 API",
			Subject:   userID.String(),
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expires_at),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(a.accessSecret))
	if err != nil {
		return "", time.Time{}, err
	}
	return tokenStr, expires_at, nil
}

func (a *AuthManager) VerifyAccessToken(tokenStr string) (uuid.UUID, string, error) {
	claims := &AccessToken{}

	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		return []byte(a.accessSecret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired(), jwt.WithIssuer("Lattice v2.0 API"))
	if err != nil || !token.Valid {
		return uuid.Nil, "", fiber.ErrUnauthorized
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, "", fiber.ErrUnauthorized
	}
	return userID, claims.Role, nil
}

func (a *AuthManager) GenerateRefreshToken() (string, time.Time) {
	expires_at := time.Now().Add(a.refreshTokenTTL)
	return uuid.NewString(), expires_at
}

func HashToken(token string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(token)))
}
