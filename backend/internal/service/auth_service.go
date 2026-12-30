package service

import (
	"context"
	"errors"
	"time"

	"github.com/Shivraj1712/Lattice.git/internal/auth"
	"github.com/Shivraj1712/Lattice.git/internal/models"
	"github.com/Shivraj1712/Lattice.git/internal/repository"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type AuthServiceInterface interface {
	Signup(ctx context.Context, email, password, name string) (accessToken string, accessExpiresAt time.Time, refreshToken string, refreshExpiresAt time.Time, err error)
	Login(ctx context.Context, email, password string) (accessToken string, accessExpiresAt time.Time, refreshToken string, refreshExpiresAt time.Time, err error)
	OAuthLogin(ctx context.Context, provider, providerID, email, name, avatarURL string) (accessToken string, accessExpiresAt time.Time, refreshToken string, refreshExpiresAt time.Time, err error)
	Refresh(ctx context.Context, refreshToken string) (accessToken string, accessExpiresAt time.Time, err error)
	Logout(ctx context.Context, refreshToken string) error
}

type authService struct {
	repo repository.AuthRepoInterface
	jwt  auth.JWTInterface
}

func NewAuthService(repo repository.AuthRepoInterface, jwt auth.JWTInterface) AuthServiceInterface {
	return &authService{
		repo: repo,
		jwt:  jwt,
	}
}

func (s *authService) Signup(ctx context.Context, email, password, name string) (accessToken string, accessExpiresAt time.Time, refreshToken string, refreshExpiresAt time.Time, err error) {
	_, err = s.repo.GetUserByEmail(ctx, email)
	if err == nil {
		return "", time.Time{}, "", time.Time{}, fiber.ErrConflict
	}
	if !errors.Is(err, fiber.ErrNotFound) {
		return "", time.Time{}, "", time.Time{}, err
	}
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return "", time.Time{}, "", time.Time{}, err
	}
	user, err := s.repo.CreateUser(ctx, &models.User{
		ID:             uuid.New(),
		Name:           name,
		Email:          email,
		PasswordHash:   &passwordHash,
		AuthProvider:   "local",
		AuthProviderID: nil,
		Role:           "user",
		AvatarURL:      "",
		AvatarPublicID: nil,
		CreatedAt:      time.Now(),
		UpdatedAt:      nil,
	})
	if err != nil {
		return "", time.Time{}, "", time.Time{}, err
	}
	accessToken, accessExpiresAt, err = s.jwt.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return "", time.Time{}, "", time.Time{}, err
	}
	refreshToken, refreshExpiresAt = s.jwt.GenerateRefreshToken()
	err = s.repo.SaveRefreshToken(ctx, user.ID, auth.HashToken(refreshToken), refreshExpiresAt)
	if err != nil {
		return "", time.Time{}, "", time.Time{}, err
	}
	return accessToken, accessExpiresAt, refreshToken, refreshExpiresAt, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (accessToken string, accessExpiresAt time.Time, refreshToken string, refreshExpiresAt time.Time, err error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, fiber.ErrNotFound) {
			return "", time.Time{}, "", time.Time{}, fiber.ErrUnauthorized
		}
		return "", time.Time{}, "", time.Time{}, fiber.ErrInternalServerError
	}
	if user.AuthProvider != "local" || user.PasswordHash == nil {
		return "", time.Time{}, "", time.Time{}, fiber.NewError(fiber.StatusBadRequest, "Try using Google as account was registered using Google authentication")
	}
	check, err := auth.VerifyPassword(password, *user.PasswordHash)
	if err != nil {
		return "", time.Time{}, "", time.Time{}, fiber.ErrInternalServerError
	} else if !check {
		return "", time.Time{}, "", time.Time{}, fiber.ErrUnauthorized
	}
	accessToken, accessExpiresAt, err = s.jwt.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return "", time.Time{}, "", time.Time{}, err
	}
	refreshToken, refreshExpiresAt = s.jwt.GenerateRefreshToken()
	err = s.repo.SaveRefreshToken(ctx, user.ID, auth.HashToken(refreshToken), refreshExpiresAt)
	if err != nil {
		return "", time.Time{}, "", time.Time{}, err
	}
	return accessToken, accessExpiresAt, refreshToken, refreshExpiresAt, nil
}

func (s *authService) OAuthLogin(ctx context.Context, provider, providerID, email, name, avatarURL string) (accessToken string, accessExpiresAt time.Time, refreshToken string, refreshExpiresAt time.Time, err error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err == nil {
		if user.AuthProvider != provider || user.AuthProviderID == nil || *user.AuthProviderID != providerID {
			return "", time.Time{}, "", time.Time{}, fiber.NewError(fiber.StatusConflict, "Account already exists with a different sign-in method")
		}
		accessToken, accessExpiresAt, err = s.jwt.GenerateAccessToken(user.ID, user.Role)
		if err != nil {
			return "", time.Time{}, "", time.Time{}, err
		}
		refreshToken, refreshExpiresAt = s.jwt.GenerateRefreshToken()
		err = s.repo.SaveRefreshToken(ctx, user.ID, auth.HashToken(refreshToken), refreshExpiresAt)
		if err != nil {
			return "", time.Time{}, "", time.Time{}, err
		}
		return accessToken, accessExpiresAt, refreshToken, refreshExpiresAt, nil
	} else {
		if !errors.Is(err, fiber.ErrNotFound) {
			return "", time.Time{}, "", time.Time{}, err
		}
		newUser, err := s.repo.CreateUser(ctx, &models.User{
			ID:             uuid.New(),
			Name:           name,
			Email:          email,
			PasswordHash:   nil,
			AvatarURL:      avatarURL,
			AuthProvider:   provider,
			AuthProviderID: &providerID,
			Role:           "user",
			CreatedAt:      time.Now(),
			UpdatedAt:      nil,
		})
		if err != nil {
			return "", time.Time{}, "", time.Time{}, err
		}
		accessToken, accessExpiresAt, err = s.jwt.GenerateAccessToken(newUser.ID, newUser.Role)
		if err != nil {
			return "", time.Time{}, "", time.Time{}, err
		}
		refreshToken, refreshExpiresAt = s.jwt.GenerateRefreshToken()
		err = s.repo.SaveRefreshToken(ctx, newUser.ID, auth.HashToken(refreshToken), refreshExpiresAt)
		if err != nil {
			return "", time.Time{}, "", time.Time{}, err
		}
		return accessToken, accessExpiresAt, refreshToken, refreshExpiresAt, nil
	}
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (accessToken string, accessExpiresAt time.Time, err error) {
	userID, err := s.repo.GetRefreshToken(ctx, auth.HashToken(refreshToken))
	if err != nil {
		return "", time.Time{}, err
	}
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return "", time.Time{}, err
	}
	accessToken, accessExpiresAt, err = s.jwt.GenerateAccessToken(userID, user.Role)
	if err != nil {
		return "", time.Time{}, err
	}
	return accessToken, accessExpiresAt, nil
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	return s.repo.RevokeRefreshToken(ctx, auth.HashToken(refreshToken))
}
