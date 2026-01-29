package auth

import (
	"context"
	"time"
)

type AuthUser struct {
	ID           int64
	PasswordHash string
}

type UsersRepo interface {
	// for login
	GetAuthUserByEmailOrPhone(ctx context.Context, identifier string) (AuthUser, error)

	// for register
	Create(ctx context.Context, email, phone *string, name string, passwordHash string) (int64, error)
	AssignRoleByCode(ctx context.Context, userID int64, roleCode string) error
}

type RefreshRepo interface {
	Store(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time, userAgent, ip *string) error
	GetUserIDIfValid(ctx context.Context, tokenHash string) (int64, error)
	RevokeByHash(ctx context.Context, tokenHash string) error
}
