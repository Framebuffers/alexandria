package models

import (
	"time"
	"uuid"
)

// AuditAction is a change that was made to a user, their vault, their keys or their tokens.
type AuditAction string

const (
	AuditUserCreated        AuditAction = "user.created"
	AuditVaultCreated       AuditAction = "vault.created"
	AuditPasswordChanged    AuditAction = "password.changed"
	AuditCredentialStored   AuditAction = "credential.stored"
	AuditCredentialReplaced AuditAction = "credential.replaced"
	AuditTokenIssued        AuditAction = "token.issued"
	AuditTokenRevoked       AuditAction = "token.revoked"
	AuditTokenExpired       AuditAction = "token.expired"
	AuditSessionStarted     AuditAction = "session.started"
	AuditSessionEnded       AuditAction = "session.ended"
)

// AuditEvent is one change. It names what changed and never holds a key, token, password
// or personal data: the user is only an ID.
type AuditEvent struct {
	ID        int64       `json:"id"`
	UserRef   uuid.UUID   `json:"-"`
	Action    AuditAction `json:"action"`
	Subject   string      `json:"subject"`
	EventKey  string      `json:"-"`
	CreatedAt time.Time   `json:"createdAt"`
}
