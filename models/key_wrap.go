package models

import (
	"time"
	"uuid"

	"go.laravel.com/db"

	"github.com/framebuffers/alexandria/vault"
)

// WrapMethod is what unlocks a wrap.
type WrapMethod string

const WrapPassword WrapMethod = "password"

// KeyWrap is one locked copy of a user's data key. The data key itself is never stored.
type KeyWrap struct {
	ID         int64                       `json:"id"`
	UserRef    uuid.UUID                   `json:"-"`
	Method     WrapMethod                  `json:"method"`
	Salt       []byte                      `json:"-"`
	KDFParams  db.JSON[vault.Argon2Params] `json:"-" db:"kdf_params"`
	WrappedKey []byte                      `json:"-"`
	CreatedAt  time.Time                   `json:"createdAt"`
	UpdatedAt  time.Time                   `json:"updatedAt"`
}

// Context ties the wrapped key to its owner and method, so it cannot be opened from another row.
func (k KeyWrap) Context() string {
	return "wrap:" + k.UserRef.String() + ":" + string(k.Method)
}

// PasswordWrap is the row in the shape the vault opens.
func (k KeyWrap) PasswordWrap() vault.PasswordWrap {
	return vault.PasswordWrap{Salt: k.Salt, Params: k.KDFParams.V, WrappedKey: k.WrappedKey}
}
