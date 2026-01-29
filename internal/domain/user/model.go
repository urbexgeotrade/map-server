package user

import "time"

type User struct {
	ID           int64
	Email        *string
	Phone        *string
	Name         string
	PasswordHash *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
