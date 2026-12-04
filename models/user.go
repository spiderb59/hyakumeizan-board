package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// User represents an authenticated application user.
type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// CurrentUser returns the authenticated User from ctx, or nil.
func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
