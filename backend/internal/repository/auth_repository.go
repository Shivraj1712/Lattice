package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Shivraj1712/Lattice.git/internal/models"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthRepoInterface interface {
	CreateUser(ctx context.Context, user *models.User) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, userID uuid.UUID) (*models.User, error)
	SaveRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error
	GetRefreshToken(ctx context.Context, tokenHash string) (uuid.UUID, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
}

type authRepoHandler struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) AuthRepoInterface {
	return &authRepoHandler{
		db: db,
	}
}

func scanUser(row pgx.Row) (*models.User, error) {
	var user models.User
	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.AuthProvider,
		&user.AuthProviderID,
		&user.AvatarURL,
		&user.AvatarPublicID,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fiber.ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, fiber.ErrConflict
		}
		return nil, fiber.ErrInternalServerError
	}
	return &user, nil
}

func (a *authRepoHandler) CreateUser(ctx context.Context, user *models.User) (*models.User, error) {

	const query = `
		INSERT INTO users (name, email, password_hash, auth_provider, auth_provider_id, avatar_url)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, name, email, password_hash, auth_provider, auth_provider_id, COALESCE(avatar_url, ''), avatar_public_id, role, created_at, updated_at`

	return scanUser(a.db.QueryRow(
		ctx,
		query,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.AuthProvider,
		user.AuthProviderID,
		user.AvatarURL,
	))
}

func (a *authRepoHandler) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	const query = `
		SELECT id, name, email, password_hash, auth_provider, auth_provider_id, COALESCE(avatar_url, ''), avatar_public_id, role, created_at, updated_at
		FROM users
		WHERE email = $1`

	return scanUser(a.db.QueryRow(ctx, query, email))
}

func (a *authRepoHandler) GetUserByID(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	const query = `
		SELECT id, name, email, password_hash, auth_provider, auth_provider_id, COALESCE(avatar_url, ''), avatar_public_id, role, created_at, updated_at
		FROM users
		WHERE id = $1`

	return scanUser(a.db.QueryRow(ctx, query, userID))
}

func (a *authRepoHandler) SaveRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	const query = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)`

	if _, err := a.db.Exec(ctx, query, userID, tokenHash, expiresAt); err != nil {
		return fiber.ErrInternalServerError
	}
	return nil
}

func (a *authRepoHandler) GetRefreshToken(ctx context.Context, tokenHash string) (uuid.UUID, error) {
	const query = `
		SELECT user_id
		FROM refresh_tokens
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()`

	var userID uuid.UUID
	err := a.db.QueryRow(ctx, query, tokenHash).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, fiber.ErrUnauthorized
		}
		return uuid.Nil, fiber.ErrInternalServerError
	}
	return userID, nil
}

func (a *authRepoHandler) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	const query = `
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL`

	tag, err := a.db.Exec(ctx, query, tokenHash)
	if err != nil {
		return fiber.ErrInternalServerError
	}
	if tag.RowsAffected() == 0 {
		return fiber.ErrNotFound
	}
	return nil
}
