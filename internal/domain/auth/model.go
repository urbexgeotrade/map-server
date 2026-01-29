package auth

import "time"

type Tokens struct {
	AccessToken  string
	RefreshToken string
}

type RefreshToken struct {
	ID        int64
	UserID    int64
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	UserAgent *string
	IP        *string
}
