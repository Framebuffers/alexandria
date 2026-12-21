package models

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/db"
)

// Scope is one thing a token may do. No scope reads a BCN key or issues a token.
type Scope string

const (
	ScopeLawsRead    Scope = "laws:read"
	ScopeLawsExport  Scope = "laws:export"
	ScopeCatalogRead Scope = "catalog:read"
	ScopeUsageRead   Scope = "usage:read"
)

// AccessToken lets a program act for a user. It holds its own locked copy of the user's data key,
// so a request can open their BCN key without their password. The token itself is never stored.
type AccessToken struct {
	ID         int64            `json:"id"`
	UserRef    uuid.UUID        `json:"-"`
	Name       string           `json:"name"`
	TokenHash  string           `json:"-"`
	WrappedKey []byte           `json:"-"`
	Scopes     db.JSON[[]Scope] `json:"scopes"`
	ExpiresAt  *time.Time       `json:"expiresAt"`
	LastUsedAt *time.Time       `json:"lastUsedAt"`
	RevokedAt  *time.Time       `json:"revokedAt"`
	CreatedAt  time.Time        `json:"createdAt"`
	UpdatedAt  time.Time        `json:"updatedAt"`
}

// Context ties the wrapped key to its owner and token name, so it cannot be opened from another row.
func (t AccessToken) Context() string {
	return "token:" + t.UserRef.String() + ":" + t.Name
}

// Scopes are all the scopes a token can be given.
var Scopes = []Scope{ScopeLawsRead, ScopeLawsExport, ScopeCatalogRead, ScopeUsageRead}

// ParseScopes reads a comma-separated list. Repeats are dropped, and an unknown scope is an error.
func ParseScopes(list string) ([]Scope, error) {
	var scopes []Scope
	for part := range strings.SplitSeq(list, ",") {
		scope := Scope(strings.TrimSpace(part))
		if !slices.Contains(Scopes, scope) {
			return nil, fmt.Errorf("unknown scope %q, use any of %v", scope, Scopes)
		}
		if !slices.Contains(scopes, scope) {
			scopes = append(scopes, scope)
		}
	}
	return scopes, nil
}
