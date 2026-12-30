package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID             uuid.UUID  `json:"id"`
	Name           string     `json:"name"`
	Email          string     `json:"email"`
	PasswordHash   *string    `json:"-"`
	AuthProvider   string     `json:"auth_provider"`
	AuthProviderID *string    `json:"auth_provider_id,omitempty"`
	AvatarURL      string     `json:"avatar_url"`
	AvatarPublicID *string    `json:"avatar_public_id,omitempty"`
	Role           string     `json:"role"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty"`
}

