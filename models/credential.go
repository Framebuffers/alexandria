package models

import (
	"time"
	"uuid"
)

// Provider is the service a credential is for.
type Provider string

const ProviderBCN Provider = "bcn"

// DefaultLabel names a user's key for a provider while they have only one.
const DefaultLabel = "main"

// Credential is a user's key for an outside service, sealed with their data key.
type Credential struct {
	ID          int64      `json:"id"`
	UserRef     uuid.UUID  `json:"-"`
	Provider    Provider   `json:"provider"`
	Label       string     `json:"label"`
	Sealed      []byte     `json:"-"`
	Fingerprint string     `json:"-"`
	LastUsedAt  *time.Time `json:"lastUsedAt"`
	RevokedAt   *time.Time `json:"revokedAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// Context ties the sealed key to its owner, provider and label, so it cannot be opened from another row.
func (c Credential) Context() string {
	return "credential:" + c.UserRef.String() + ":" + string(c.Provider) + ":" + c.Label
}
