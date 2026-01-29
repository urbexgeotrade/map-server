package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/urbexgeotrade/map-server/internal/domain/auth"
)

type UsersRepo struct{ db *DB }

func NewUsersRepo(db *DB) *UsersRepo { return &UsersRepo{db: db} }

type UserRow struct {
	ID           int64
	Email        *string
	Phone        *string
	Name         string
	PasswordHash *string
}

func (r *UsersRepo) GetByEmailOrPhone(ctx context.Context, identifier string) (UserRow, error) {
	const q = `
		SELECT id, email, phone, name, password_hash
		FROM users
		WHERE email = $1 OR phone = $1
		LIMIT 1`
	var u UserRow
	err := r.db.Pool.QueryRow(ctx, q, identifier).Scan(&u.ID, &u.Email, &u.Phone, &u.Name, &u.PasswordHash)
	if err != nil {
		if err == pgx.ErrNoRows {
			return UserRow{}, fmt.Errorf("user not found")
		}
		return UserRow{}, err
	}
	return u, nil
}

func (r *UsersRepo) GetAuthUserByEmailOrPhone(ctx context.Context, identifier string) (auth.AuthUser, error) {
	const q = `
		SELECT id, password_hash
		FROM users
		WHERE (email = $1 OR phone = $1)
		AND password_hash IS NOT NULL
		LIMIT 1`
	var u auth.AuthUser
	err := r.db.Pool.QueryRow(ctx, q, identifier).Scan(&u.ID, &u.PasswordHash)
	if err != nil {
		if err == pgx.ErrNoRows {
			return auth.AuthUser{}, errors.New("not found")
		}
		return auth.AuthUser{}, err
	}
	return u, nil
}

func (r *UsersRepo) Create(ctx context.Context, email, phone *string, name string, passwordHash string) (int64, error) {
	const q = `
		INSERT INTO users (email, phone, name, password_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING id`
	var id int64
	if err := r.db.Pool.QueryRow(ctx, q, email, phone, name, passwordHash).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *UsersRepo) AssignRoleByCode(ctx context.Context, userID int64, roleCode string) error {
	const q = `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, roles.id
		FROM roles
		WHERE roles.code = $2
		ON CONFLICT DO NOTHING`
	_, err := r.db.Pool.Exec(ctx, q, userID, roleCode)
	return err
}
