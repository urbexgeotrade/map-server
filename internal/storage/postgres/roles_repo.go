package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type RolesRepo struct{ db *DB }

func NewRolesRepo(db *DB) *RolesRepo { return &RolesRepo{db: db} }

// HasRole checks if user has roleCode
func (r *RolesRepo) HasRole(ctx context.Context, userID int64, roleCode string) (bool, error) {
	const q = `
		SELECT 1
		FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1 AND r.code = $2
		LIMIT 1`
	var one int
	err := r.db.Pool.QueryRow(ctx, q, userID, roleCode).Scan(&one)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// HasAnyRole checks any role in list
func (r *RolesRepo) HasAnyRole(ctx context.Context, userID int64, roleCodes []string) (bool, error) {
	const q = `
		SELECT 1
		FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1 AND r.code = ANY($2)
		LIMIT 1`
	var one int
	err := r.db.Pool.QueryRow(ctx, q, userID, roleCodes).Scan(&one)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
