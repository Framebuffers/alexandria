package keyring

import (
	"context"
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

// ErrTokenChanged means the active token of that name is not the one the caller saw.
var ErrTokenChanged = errors.New("keyring: the token changed while it was being issued")

// NewTokenRequest says what the token to issue may do. Replaces is the active token of the same
// name, or nil when there is none.
type NewTokenRequest struct {
	UserRef   uuid.UUID
	Name      string
	Scopes    []models.Scope
	ExpiresAt *time.Time
	Replaces  *models.AccessToken
}

// IssueToken stores a new token and returns it. This is the only time it can be read.
func IssueToken(ctx context.Context, dataKey []byte, request NewTokenRequest) (string, error) {
	token := vault.NewToken()
	row := models.AccessToken{UserRef: request.UserRef, Name: request.Name}
	wrapped, err := vault.WrapWithToken(dataKey, token, row.Context())
	if err != nil {
		return "", err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		now := time.Now()
		if request.Replaces != nil {
			revoked, err := db.Table("access_tokens").
				Where("id", "=", request.Replaces.ID).
				WhereNull("revoked_at").
				Update(ctx, revocation(now))
			if err != nil {
				return err
			}
			if revoked > 0 {
				err = audit.Record(ctx, request.UserRef, models.AuditTokenRevoked, tokenSubject(request.Replaces.ID), request.Replaces.ID)
				if err != nil {
					return err
				}
			}
		}

		// Ignored when another active token has the name. Returning an error undoes the revoke.
		inserted, err := db.Table("access_tokens").InsertOrIgnore(ctx, db.Values{
			"user_ref":    request.UserRef,
			"name":        request.Name,
			"token_hash":  vault.HashToken(token),
			"wrapped_key": wrapped,
			"scopes":      db.JSON[[]models.Scope]{V: request.Scopes},
			"expires_at":  request.ExpiresAt,
			"created_at":  now,
			"updated_at":  now,
		})
		if err != nil {
			return err
		}
		if inserted == 0 {
			return ErrTokenChanged
		}
		issued, err := ActiveToken(ctx, request.UserRef, request.Name)
		if err != nil {
			return err
		}
		return audit.Record(ctx, request.UserRef, models.AuditTokenIssued, tokenSubject(issued.ID), issued.ID)
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

// ActiveToken returns the user's token of that name that is not revoked, or nil.
func ActiveToken(ctx context.Context, userRef uuid.UUID, name string) (*models.AccessToken, error) {
	tokens, err := model.Query[models.AccessToken]().
		Where("user_ref", "=", userRef).
		Where("name", "=", name).
		WhereNull("revoked_at").
		Get(ctx)
	if err != nil || len(tokens) == 0 {
		return nil, err
	}
	return &tokens[0], nil
}

// RevokeToken stops the user's token of that name. It reports false when none was active.
func RevokeToken(ctx context.Context, userRef uuid.UUID, name string) (bool, error) {
	token, err := ActiveToken(ctx, userRef, name)
	if err != nil || token == nil {
		return false, err
	}
	return revoke(ctx, *token, models.AuditTokenRevoked)
}

// RevokeTokenByID stops one of the user's tokens. It reports false when the user has no active
// token with that ID.
func RevokeTokenByID(ctx context.Context, userRef uuid.UUID, id int64) (bool, error) {
	tokens, err := model.Query[models.AccessToken]().
		Where("id", "=", id).
		Where("user_ref", "=", userRef).
		WhereNull("revoked_at").
		Get(ctx)
	if err != nil || len(tokens) == 0 {
		return false, err
	}
	return revoke(ctx, tokens[0], models.AuditTokenRevoked)
}

// ActiveTokens lists the user's tokens that are not revoked, oldest first.
func ActiveTokens(ctx context.Context, userRef uuid.UUID) ([]models.AccessToken, error) {
	return model.Query[models.AccessToken]().
		Where("user_ref", "=", userRef).
		WhereNull("revoked_at").
		OrderBy("id").
		Get(ctx)
}

// RevokeExpired revokes every token whose time has run out, so none keeps its copy of a data key.
// It reports how many it revoked.
func RevokeExpired(ctx context.Context) (int, error) {
	tokens, err := model.Query[models.AccessToken]().
		WhereNull("revoked_at").
		Where("expires_at", "<=", time.Now()).
		Get(ctx)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, token := range tokens {
		revoked, err := revoke(ctx, token, models.AuditTokenExpired)
		if err != nil {
			return count, err
		}
		if revoked {
			count++
		}
	}
	return count, nil
}

// revoke stops one token and records why, unless another run got there first.
func revoke(ctx context.Context, token models.AccessToken, why models.AuditAction) (bool, error) {
	var revoked int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		revoked, err = db.Table("access_tokens").
			Where("id", "=", token.ID).
			WhereNull("revoked_at").
			Update(ctx, revocation(time.Now()))
		if err != nil || revoked == 0 {
			return err
		}
		return audit.Record(ctx, token.UserRef, why, tokenSubject(token.ID), token.ID)
	})
	return revoked > 0, err
}

// revocation also erases the token's copy of the data key. The database can keep the old bytes in
// its files and backups for a while, so this is not instant against someone who holds those.
func revocation(now time.Time) db.Values {
	return db.Values{"revoked_at": now, "updated_at": now, "wrapped_key": []byte{}}
}

// tokenSubject names a token in the audit trail by ID: its name is free text, and may be personal.
func tokenSubject(id int64) string {
	return "token:" + strconv.FormatInt(id, 10)
}

// UsableToken returns the token's row, or nil when it is unknown, revoked or expired.
func UsableToken(ctx context.Context, token string) (*models.AccessToken, error) {
	rows, err := model.Query[models.AccessToken]().
		Where("token_hash", "=", vault.HashToken(token)).
		WhereNull("revoked_at").
		Get(ctx)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	// The hourly sweep revokes expired tokens late, so the date is checked here too.
	if end := rows[0].ExpiresAt; end != nil && !end.After(time.Now()) {
		return nil, nil
	}
	return &rows[0], nil
}

// MarkUsed notes when the token was last used.
func MarkUsed(ctx context.Context, id int64) error {
	_, err := db.Table("access_tokens").Where("id", "=", id).Update(ctx, db.Values{"last_used_at": time.Now()})
	return err
}
