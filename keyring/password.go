// Package keyring keeps each user's vault in the database. Every write here is idempotent.
package keyring

import (
	"context"
	"crypto/rand"
	"errors"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/audit"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/vault"
)

// ErrPasswordChanged means another request changed the password at the same moment.
var ErrPasswordChanged = errors.New("keyring: the password changed while it was being changed")

// Create gives the user a vault and returns its data key. A user who has one keeps it: the password
// unlocks it, and a wrong one is vault.ErrOpen.
func Create(ctx context.Context, userRef uuid.UUID, password string) ([]byte, error) {
	wrap := models.KeyWrap{UserRef: userRef, Method: models.WrapPassword}
	locked, err := vault.WrapWithPassword(vault.NewKey(), password, wrap.Context())
	if err != nil {
		return nil, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		now := time.Now()
		inserted, err := db.Table("key_wraps").InsertOrIgnore(ctx, db.Values{
			"user_ref":    userRef,
			"method":      wrap.Method,
			"salt":        locked.Salt,
			"kdf_params":  db.JSON[vault.Argon2Params]{V: locked.Params},
			"wrapped_key": locked.WrappedKey,
			"created_at":  now,
			"updated_at":  now,
		})
		if err != nil || inserted == 0 {
			return err
		}
		return audit.Record(ctx, userRef, models.AuditVaultCreated, string(wrap.Method), userRef)
	})
	if err != nil {
		return nil, err
	}

	// Read back: the row may be an older one, and only its key counts.
	return Unlock(ctx, userRef, password)
}

// HasVault says whether the user has chosen a vault password.
func HasVault(ctx context.Context, userRef uuid.UUID) (bool, error) {
	return model.Query[models.KeyWrap]().
		Where("user_ref", "=", userRef).
		Where("method", "=", models.WrapPassword).
		Exists(ctx)
}

// Unlock returns the user's data key.
func Unlock(ctx context.Context, userRef uuid.UUID, password string) ([]byte, error) {
	wrap, err := passwordWrap(ctx, userRef)
	if err != nil {
		return nil, err
	}
	return wrap.PasswordWrap().Unwrap(password, wrap.Context())
}

// ChangePassword locks the same data key with a new password, so stored keys stay readable.
// Repeating a change that already happened does nothing.
func ChangePassword(ctx context.Context, userRef uuid.UUID, current, next string) error {
	wrap, err := passwordWrap(ctx, userRef)
	if err != nil {
		return err
	}
	if _, err := wrap.PasswordWrap().Unwrap(next, wrap.Context()); err == nil {
		return nil
	}

	dataKey, err := wrap.PasswordWrap().Unwrap(current, wrap.Context())
	if err != nil {
		return err
	}
	locked, err := vault.WrapWithPassword(dataKey, next, wrap.Context())
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		// Only the wrap that was read is replaced, so a change made meanwhile is not overwritten.
		updated, err := db.Table("key_wraps").
			Where("id", "=", wrap.ID).
			Where("wrapped_key", "=", wrap.WrappedKey).
			Update(ctx, db.Values{
				"salt":        locked.Salt,
				"kdf_params":  db.JSON[vault.Argon2Params]{V: locked.Params},
				"wrapped_key": locked.WrappedKey,
				"updated_at":  time.Now(),
			})
		if err != nil {
			return err
		}
		if updated == 0 {
			// Fine if the other change set this same password.
			latest, err := passwordWrap(ctx, userRef)
			if err != nil {
				return err
			}
			if _, err := latest.PasswordWrap().Unwrap(next, latest.Context()); err != nil {
				return ErrPasswordChanged
			}
			return nil
		}
		// A wrap can change many times, so each change gets a random ID of its own.
		return audit.Record(ctx, userRef, models.AuditPasswordChanged, string(wrap.Method), rand.Text())
	})
}

func passwordWrap(ctx context.Context, userRef uuid.UUID) (models.KeyWrap, error) {
	return model.Query[models.KeyWrap]().
		Where("user_ref", "=", userRef).
		Where("method", "=", models.WrapPassword).
		First(ctx)
}
