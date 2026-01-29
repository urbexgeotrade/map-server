package postgres

import (
	"context"
	"time"
)

type RefreshTokensRepo struct{ db *DB }

func NewRefreshTokensRepo(db *DB) *RefreshTokensRepo { return &RefreshTokensRepo{db: db} }

func (r *RefreshTokensRepo) Store(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time, userAgent, ip *string) error {
	const q = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at, user_agent, ip)
		VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.Pool.Exec(ctx, q, userID, tokenHash, expiresAt, userAgent, ip)
	return err
}

func (r *RefreshTokensRepo) RevokeByHash(ctx context.Context, tokenHash string) error {
	const q = `UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`
	_, err := r.db.Pool.Exec(ctx, q, tokenHash)
	return err
}

func (r *RefreshTokensRepo) GetUserIDIfValid(ctx context.Context, tokenHash string) (int64, error) {
	const q = `
		SELECT user_id
		FROM refresh_tokens
		WHERE token_hash = $1
		AND revoked_at IS NULL
		AND expires_at > now()
		LIMIT 1`
	var userID int64
	err := r.db.Pool.QueryRow(ctx, q, tokenHash).Scan(&userID)
	return userID, err
}
