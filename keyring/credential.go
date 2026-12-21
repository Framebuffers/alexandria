package keyring

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/audit"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/vault"
)

// ErrKeyChanged means another request stored a different key at the same moment.
var ErrKeyChanged = errors.New("keyring: the key changed while it was being stored")

// StoreKey seals secret as the user's active key for a provider. The same key again changes
// nothing. A different one revokes the old row, erasing its sealed
// key, and adds a new one.
func StoreKey(ctx context.Context, userRef uuid.UUID, dataKey []byte, provider models.Provider, label, secret string) (models.Credential, error) {
	next := models.Credential{UserRef: userRef, Provider: provider, Label: label}

	fingerprint, err := vault.Fingerprint(dataKey, []byte(secret))
	if err != nil {
		return next, err
	}
	sealed, err := vault.Seal(dataKey, []byte(secret), next.Context())
	if err != nil {
		return next, err
	}

	var stored models.Credential
	err = db.Transaction(ctx, func(ctx context.Context) error {
		now := time.Now()
		revoked, err := db.Table("credentials").
			Where("user_ref", "=", userRef).
			Where("provider", "=", provider).
			Where("label", "=", label).
			Where("fingerprint", "!=", fingerprint).
			WhereNull("revoked_at").
			Update(ctx, db.Values{"revoked_at": now, "updated_at": now, "sealed": []byte{}})
		if err != nil {
			return err
		}

		// Ignored when an active row is left, which can only be this same key.
		inserted, err := db.Table("credentials").InsertOrIgnore(ctx, db.Values{
			"user_ref":    userRef,
			"provider":    provider,
			"label":       label,
			"sealed":      sealed,
			"fingerprint": fingerprint,
			"created_at":  now,
			"updated_at":  now,
		})
		if err != nil {
			return err
		}

		stored, err = activeCredential(ctx, userRef, provider, label)
		if err != nil {
			return err
		}
		if stored.Fingerprint != fingerprint {
			return ErrKeyChanged
		}
		if inserted == 0 {
			return nil
		}
		action := models.AuditCredentialStored
		if revoked > 0 {
			action = models.AuditCredentialReplaced
		}
		return audit.Record(ctx, userRef, action, string(provider)+":"+strconv.FormatInt(stored.ID, 10), stored.ID)
	})
	return stored, err
}

// Key opens the user's active key for a provider, and says which credential it is.
func Key(ctx context.Context, userRef uuid.UUID, dataKey []byte, provider models.Provider, label string) (string, models.Credential, error) {
	credential, err := activeCredential(ctx, userRef, provider, label)
	if err != nil {
		return "", credential, err
	}
	secret, err := vault.Open(dataKey, credential.Sealed, credential.Context())
	return string(secret), credential, err
}

// StoredCredential returns the user's active key for a provider, still sealed, or nil.
func StoredCredential(ctx context.Context, userRef uuid.UUID, provider models.Provider, label string) (*models.Credential, error) {
	credential, err := activeCredential(ctx, userRef, provider, label)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &credential, nil
}

func activeCredential(ctx context.Context, userRef uuid.UUID, provider models.Provider, label string) (models.Credential, error) {
	return model.Query[models.Credential]().
		Where("user_ref", "=", userRef).
		Where("provider", "=", provider).
		Where("label", "=", label).
		WhereNull("revoked_at").
		First(ctx)
}
