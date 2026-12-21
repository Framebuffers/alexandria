package models

import (
	"context"
	"strconv"
	"time"
	"uuid"

	"go.laravel.com/auth"
)

// EmailPattern requires a domain that ends in a dot and a top-level domain, which the framework's
// email rule does not: it accepts user@localhost.
const EmailPattern = `^[^@\s]+@[^@\s]+\.(\p{L}{2,}|xn--[A-Za-z0-9-]+)$`

// MinPasswordLength is the shortest password an account may choose. It protects the vault.
const MinPasswordLength = 12

// User holds personal data. Other tables know a user only by Ref, which says nothing about them.
type User struct {
	ID              int64      `json:"id"`
	Ref             uuid.UUID  `json:"-" db:",default"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"emailVerifiedAt"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

// AuthPassword is empty, which no password matches: there is no login hash to attack. Logging in is
// opening the vault.
func (u User) AuthPassword() string {
	return ""
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
