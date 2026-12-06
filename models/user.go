package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	TeamID          int64      `json:"team_id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Team *Team `json:"team,omitzero" model:"belongs_to"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
