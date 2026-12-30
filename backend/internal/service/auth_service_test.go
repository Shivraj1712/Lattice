package service

import (
	"context"
	"testing"
	"time"

	"github.com/Shivraj1712/Lattice.git/internal/auth"
	mocks "github.com/Shivraj1712/Lattice.git/internal/mock"
	"github.com/Shivraj1712/Lattice.git/internal/models"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestAuthService_Signup(t *testing.T) {
	ctx := context.Background()

	t.Run("success creates user, hashes password and saves hashed refresh token", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		userID := uuid.New()
		accessExp := time.Now().Add(15 * time.Minute)
		refreshExp := time.Now().Add(24 * time.Hour)

		repo.EXPECT().GetUserByEmail(ctx, "alice@example.com").Return(nil, fiber.ErrNotFound).Once()
		repo.EXPECT().CreateUser(ctx, mock.MatchedBy(func(u *models.User) bool {
			if u == nil || u.Email != "alice@example.com" || u.Name != "Alice" || u.AuthProvider != "local" || u.PasswordHash == nil {
				return false
			}
			ok, err := auth.VerifyPassword("password123", *u.PasswordHash)
			return err == nil && ok
		})).Return(&models.User{
			ID:           userID,
			Name:         "Alice",
			Email:        "alice@example.com",
			AuthProvider: "local",
			Role:         "user",
		}, nil).Once()
		jwtMock.EXPECT().GenerateAccessToken(userID, "user").Return("access-jwt", accessExp, nil).Once()
		jwtMock.EXPECT().GenerateRefreshToken().Return("raw-refresh-token", refreshExp).Once()
		repo.EXPECT().SaveRefreshToken(ctx, userID, auth.HashToken("raw-refresh-token"), refreshExp).Return(nil).Once()

		accessTok, gotAccessExp, refreshTok, gotRefreshExp, err := svc.Signup(ctx, "alice@example.com", "password123", "Alice")
		require.NoError(t, err)
		assert.Equal(t, "access-jwt", accessTok)
		assert.Equal(t, accessExp, gotAccessExp)
		assert.Equal(t, "raw-refresh-token", refreshTok)
		assert.Equal(t, refreshExp, gotRefreshExp)
	})

	t.Run("duplicate email returns 409 conflict", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		repo.EXPECT().GetUserByEmail(ctx, "alice@example.com").Return(&models.User{ID: uuid.New()}, nil).Once()

		_, _, _, _, err := svc.Signup(ctx, "alice@example.com", "password123", "Alice")
		assert.ErrorIs(t, err, fiber.ErrConflict)
	})

	t.Run("repository error propagates", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		repo.EXPECT().GetUserByEmail(ctx, "alice@example.com").Return(nil, fiber.ErrInternalServerError).Once()

		_, _, _, _, err := svc.Signup(ctx, "alice@example.com", "password123", "Alice")
		assert.ErrorIs(t, err, fiber.ErrInternalServerError)
	})

	t.Run("save refresh token failure propagates", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		userID := uuid.New()
		accessExp := time.Now().Add(15 * time.Minute)
		refreshExp := time.Now().Add(24 * time.Hour)

		repo.EXPECT().GetUserByEmail(ctx, "alice@example.com").Return(nil, fiber.ErrNotFound).Once()
		repo.EXPECT().CreateUser(ctx, mock.AnythingOfType("*models.User")).Return(&models.User{ID: userID, Role: "user"}, nil).Once()
		jwtMock.EXPECT().GenerateAccessToken(userID, "user").Return("access-jwt", accessExp, nil).Once()
		jwtMock.EXPECT().GenerateRefreshToken().Return("raw-refresh-token", refreshExp).Once()
		repo.EXPECT().SaveRefreshToken(ctx, userID, auth.HashToken("raw-refresh-token"), refreshExp).Return(fiber.ErrInternalServerError).Once()

		_, _, _, _, err := svc.Signup(ctx, "alice@example.com", "password123", "Alice")
		assert.ErrorIs(t, err, fiber.ErrInternalServerError)
	})
}

func TestAuthService_Login(t *testing.T) {
	ctx := context.Background()
	hashedPW, err := auth.HashPassword("password123")
	require.NoError(t, err)

	t.Run("success issues and saves tokens", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		userID := uuid.New()
		accessExp := time.Now().Add(15 * time.Minute)
		refreshExp := time.Now().Add(24 * time.Hour)

		repo.EXPECT().GetUserByEmail(ctx, "alice@example.com").Return(&models.User{
			ID:           userID,
			Email:        "alice@example.com",
			PasswordHash: &hashedPW,
			AuthProvider: "local",
			Role:         "user",
		}, nil).Once()
		jwtMock.EXPECT().GenerateAccessToken(userID, "user").Return("access-jwt", accessExp, nil).Once()
		jwtMock.EXPECT().GenerateRefreshToken().Return("raw-refresh-token", refreshExp).Once()
		repo.EXPECT().SaveRefreshToken(ctx, userID, auth.HashToken("raw-refresh-token"), refreshExp).Return(nil).Once()

		accessTok, gotAccessExp, refreshTok, gotRefreshExp, err := svc.Login(ctx, "alice@example.com", "password123")
		require.NoError(t, err)
		assert.Equal(t, "access-jwt", accessTok)
		assert.Equal(t, accessExp, gotAccessExp)
		assert.Equal(t, "raw-refresh-token", refreshTok)
		assert.Equal(t, refreshExp, gotRefreshExp)
	})

	t.Run("unknown email maps ErrNotFound to 401", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		repo.EXPECT().GetUserByEmail(ctx, "missing@example.com").Return(nil, fiber.ErrNotFound).Once()

		_, _, _, _, err := svc.Login(ctx, "missing@example.com", "password123")
		assert.ErrorIs(t, err, fiber.ErrUnauthorized)
	})

	t.Run("google oauth user cannot log in with password", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		repo.EXPECT().GetUserByEmail(ctx, "oauth@example.com").Return(&models.User{
			ID:           uuid.New(),
			AuthProvider: "google",
			PasswordHash: nil,
		}, nil).Once()

		_, _, _, _, err := svc.Login(ctx, "oauth@example.com", "password123")
		var fe *fiber.Error
		require.ErrorAs(t, err, &fe)
		assert.Equal(t, fiber.StatusBadRequest, fe.Code)
	})

	t.Run("wrong password returns 401", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		repo.EXPECT().GetUserByEmail(ctx, "alice@example.com").Return(&models.User{
			ID:           uuid.New(),
			PasswordHash: &hashedPW,
			AuthProvider: "local",
		}, nil).Once()

		_, _, _, _, err := svc.Login(ctx, "alice@example.com", "wrong-password")
		assert.ErrorIs(t, err, fiber.ErrUnauthorized)
	})
}

func TestAuthService_OAuthLogin(t *testing.T) {
	ctx := context.Background()

	t.Run("existing user logs in without CreateUser", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		userID := uuid.New()
		providerID := "sub-1"
		accessExp := time.Now().Add(15 * time.Minute)
		refreshExp := time.Now().Add(24 * time.Hour)

		repo.EXPECT().GetUserByEmail(ctx, "oauth@example.com").Return(&models.User{
			ID:             userID,
			AuthProvider:   "google",
			AuthProviderID: &providerID,
			Role:           "user",
		}, nil).Once()
		jwtMock.EXPECT().GenerateAccessToken(userID, "user").Return("access-jwt", accessExp, nil).Once()
		jwtMock.EXPECT().GenerateRefreshToken().Return("raw-refresh-token", refreshExp).Once()
		repo.EXPECT().SaveRefreshToken(ctx, userID, auth.HashToken("raw-refresh-token"), refreshExp).Return(nil).Once()

		accessTok, _, refreshTok, _, err := svc.OAuthLogin(ctx, "google", "sub-1", "oauth@example.com", "OAuth User", "https://avatar")
		require.NoError(t, err)
		assert.Equal(t, "access-jwt", accessTok)
		assert.Equal(t, "raw-refresh-token", refreshTok)
	})

	t.Run("existing local user returns 409 conflict", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		repo.EXPECT().GetUserByEmail(ctx, "local@example.com").Return(&models.User{
			ID:           uuid.New(),
			AuthProvider: "local",
			Role:         "user",
		}, nil).Once()

		_, _, _, _, err := svc.OAuthLogin(ctx, "google", "sub-1", "local@example.com", "Local User", "https://avatar")
		var fe *fiber.Error
		require.ErrorAs(t, err, &fe)
		assert.Equal(t, fiber.StatusConflict, fe.Code)
	})

	t.Run("existing user with mismatched provider ID returns 409 conflict", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		otherID := "different-sub"
		repo.EXPECT().GetUserByEmail(ctx, "oauth@example.com").Return(&models.User{
			ID:             uuid.New(),
			AuthProvider:   "google",
			AuthProviderID: &otherID,
			Role:           "user",
		}, nil).Once()

		_, _, _, _, err := svc.OAuthLogin(ctx, "google", "sub-1", "oauth@example.com", "OAuth User", "https://avatar")
		var fe *fiber.Error
		require.ErrorAs(t, err, &fe)
		assert.Equal(t, fiber.StatusConflict, fe.Code)
	})

	t.Run("repository error propagates", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		repo.EXPECT().GetUserByEmail(ctx, "err@example.com").Return(nil, fiber.ErrInternalServerError).Once()

		_, _, _, _, err := svc.OAuthLogin(ctx, "google", "sub-1", "err@example.com", "Err User", "https://avatar")
		assert.ErrorIs(t, err, fiber.ErrInternalServerError)
	})

	t.Run("new user is created with oauth fields", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		userID := uuid.New()
		accessExp := time.Now().Add(15 * time.Minute)
		refreshExp := time.Now().Add(24 * time.Hour)

		repo.EXPECT().GetUserByEmail(ctx, "new@example.com").Return(nil, fiber.ErrNotFound).Once()
		repo.EXPECT().CreateUser(ctx, mock.MatchedBy(func(u *models.User) bool {
			return u != nil &&
				u.Email == "new@example.com" &&
				u.Name == "New User" &&
				u.AuthProvider == "google" &&
				u.AuthProviderID != nil && *u.AuthProviderID == "sub-2" &&
				u.PasswordHash == nil &&
				u.AvatarURL == "https://avatar"
		})).Return(&models.User{
			ID:   userID,
			Role: "user",
		}, nil).Once()
		jwtMock.EXPECT().GenerateAccessToken(userID, "user").Return("access-jwt", accessExp, nil).Once()
		jwtMock.EXPECT().GenerateRefreshToken().Return("raw-refresh-token", refreshExp).Once()
		repo.EXPECT().SaveRefreshToken(ctx, userID, auth.HashToken("raw-refresh-token"), refreshExp).Return(nil).Once()

		accessTok, _, refreshTok, _, err := svc.OAuthLogin(ctx, "google", "sub-2", "new@example.com", "New User", "https://avatar")
		require.NoError(t, err)
		assert.Equal(t, "access-jwt", accessTok)
		assert.Equal(t, "raw-refresh-token", refreshTok)
	})
}

func TestAuthService_Refresh(t *testing.T) {
	ctx := context.Background()

	t.Run("valid refresh token issues new access token", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		userID := uuid.New()
		accessExp := time.Now().Add(15 * time.Minute)

		repo.EXPECT().GetRefreshToken(ctx, auth.HashToken("raw-refresh")).Return(userID, nil).Once()
		repo.EXPECT().GetUserByID(ctx, userID).Return(&models.User{ID: userID, Role: "admin"}, nil).Once()
		jwtMock.EXPECT().GenerateAccessToken(userID, "admin").Return("new-access-jwt", accessExp, nil).Once()

		tok, exp, err := svc.Refresh(ctx, "raw-refresh")
		require.NoError(t, err)
		assert.Equal(t, "new-access-jwt", tok)
		assert.Equal(t, accessExp, exp)
	})

	t.Run("invalid or expired refresh token returns unauthorized", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		repo.EXPECT().GetRefreshToken(ctx, auth.HashToken("expired-refresh")).Return(uuid.Nil, fiber.ErrUnauthorized).Once()

		_, _, err := svc.Refresh(ctx, "expired-refresh")
		assert.ErrorIs(t, err, fiber.ErrUnauthorized)
	})
}

func TestAuthService_Logout(t *testing.T) {
	ctx := context.Background()

	t.Run("revokes hashed refresh token", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		repo.EXPECT().RevokeRefreshToken(ctx, auth.HashToken("raw-refresh")).Return(nil).Once()

		err := svc.Logout(ctx, "raw-refresh")
		assert.NoError(t, err)
	})

	t.Run("propagates ErrNotFound for missing or revoked token", func(t *testing.T) {
		repo := mocks.NewAuthRepoInterface(t)
		jwtMock := mocks.NewJWTInterface(t)
		svc := NewAuthService(repo, jwtMock)

		repo.EXPECT().RevokeRefreshToken(ctx, auth.HashToken("revoked-refresh")).Return(fiber.ErrNotFound).Once()

		err := svc.Logout(ctx, "revoked-refresh")
		assert.ErrorIs(t, err, fiber.ErrNotFound)
	})
}
