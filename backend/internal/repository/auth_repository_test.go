package repository

import (
	"errors"
	"testing"
	"time"

	"github.com/Shivraj1712/Lattice.git/internal/models"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRow struct {
	scanFn func(dest ...any) error
}

func (f fakeRow) Scan(dest ...any) error {
	return f.scanFn(dest...)
}

func TestNewAuthRepository(t *testing.T) {
	var pool *pgxpool.Pool
	repo := NewAuthRepository(pool)
	require.NotNil(t, repo)

	handler, ok := repo.(*authRepoHandler)
	require.True(t, ok)
	assert.Equal(t, pool, handler.db)
}

func TestScanUser(t *testing.T) {
	t.Run("scans full non-null user row", func(t *testing.T) {
		id := uuid.New()
		passHash := "hashed-pw"
		providerID := "google-123"
		avatarPubID := "pub-456"
		createdAt := time.Now().UTC().Truncate(time.Second)
		updatedAt := createdAt.Add(time.Minute)

		row := fakeRow{
			scanFn: func(dest ...any) error {
				require.Len(t, dest, 11)
				*(dest[0].(*uuid.UUID)) = id
				*(dest[1].(*string)) = "Alice"
				*(dest[2].(*string)) = "alice@example.com"
				*(dest[3].(**string)) = &passHash
				*(dest[4].(*string)) = "local"
				*(dest[5].(**string)) = &providerID
				*(dest[6].(*string)) = "https://example.com/a.png"
				*(dest[7].(**string)) = &avatarPubID
				*(dest[8].(*string)) = "user"
				*(dest[9].(*time.Time)) = createdAt
				*(dest[10].(**time.Time)) = &updatedAt
				return nil
			},
		}

		user, err := scanUser(row)
		require.NoError(t, err)
		require.NotNil(t, user)
		assert.Equal(t, id, user.ID)
		assert.Equal(t, "Alice", user.Name)
		assert.Equal(t, "alice@example.com", user.Email)
		require.NotNil(t, user.PasswordHash)
		assert.Equal(t, passHash, *user.PasswordHash)
		assert.Equal(t, "local", user.AuthProvider)
		require.NotNil(t, user.AuthProviderID)
		assert.Equal(t, providerID, *user.AuthProviderID)
		assert.Equal(t, "https://example.com/a.png", user.AvatarURL)
		require.NotNil(t, user.AvatarPublicID)
		assert.Equal(t, avatarPubID, *user.AvatarPublicID)
		assert.Equal(t, "user", user.Role)
		assert.Equal(t, createdAt, user.CreatedAt)
		require.NotNil(t, user.UpdatedAt)
		assert.Equal(t, updatedAt, *user.UpdatedAt)
	})

	t.Run("scans oauth row with nullable fields nil", func(t *testing.T) {
		id := uuid.New()
		createdAt := time.Now().UTC().Truncate(time.Second)

		row := fakeRow{
			scanFn: func(dest ...any) error {
				*(dest[0].(*uuid.UUID)) = id
				*(dest[1].(*string)) = "Bob"
				*(dest[2].(*string)) = "bob@example.com"
				*(dest[3].(**string)) = nil
				*(dest[4].(*string)) = "google"
				*(dest[5].(**string)) = nil
				*(dest[6].(*string)) = ""
				*(dest[7].(**string)) = nil
				*(dest[8].(*string)) = "user"
				*(dest[9].(*time.Time)) = createdAt
				*(dest[10].(**time.Time)) = nil
				return nil
			},
		}

		user, err := scanUser(row)
		require.NoError(t, err)
		assert.Equal(t, &models.User{
			ID:           id,
			Name:         "Bob",
			Email:        "bob@example.com",
			AuthProvider: "google",
			Role:         "user",
			CreatedAt:    createdAt,
		}, user)
	})

	t.Run("maps pgx.ErrNoRows to fiber.ErrNotFound", func(t *testing.T) {
		row := fakeRow{scanFn: func(dest ...any) error { return pgx.ErrNoRows }}
		user, err := scanUser(row)
		assert.Nil(t, user)
		assert.ErrorIs(t, err, fiber.ErrNotFound)
	})

	t.Run("maps unique violation 23505 to fiber.ErrConflict", func(t *testing.T) {
		row := fakeRow{scanFn: func(dest ...any) error { return &pgconn.PgError{Code: "23505"} }}
		user, err := scanUser(row)
		assert.Nil(t, user)
		assert.ErrorIs(t, err, fiber.ErrConflict)
	})

	t.Run("maps other errors to fiber.ErrInternalServerError", func(t *testing.T) {
		row := fakeRow{scanFn: func(dest ...any) error { return errors.New("connection reset") }}
		user, err := scanUser(row)
		assert.Nil(t, user)
		assert.ErrorIs(t, err, fiber.ErrInternalServerError)
	})
}
