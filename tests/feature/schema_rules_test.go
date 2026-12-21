package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/database/factories"
	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/tests"
	"github.com/framebuffers/alexandria/vault"
)

func TestExpiredTokensLoseTheirKeyOnce(t *testing.T) {
	client, user, dataKey := newVault(t)
	past, future := time.Now().Add(-time.Minute), time.Now().Add(time.Hour)
	for name, end := range map[string]*time.Time{"old": &past, "current": &future, "endless": nil} {
		request := keyring.NewTokenRequest{UserRef: user.Ref, Name: name, ExpiresAt: end}
		if _, err := keyring.IssueToken(client.Context(), dataKey, request); err != nil {
			t.Fatal(err)
		}
	}

	client.Command("token:expire").AssertSuccessful().AssertErrorOutputContains("Revoked 1 ")
	client.Command("token:expire").AssertSuccessful().AssertErrorOutputContains("Revoked 0 ")

	client.AssertDatabaseHas("access_tokens", db.Values{"name": "old", "wrapped_key": []byte{}}).
		AssertDatabaseHas("access_tokens", db.Values{"name": "current", "revoked_at": nil}).
		AssertDatabaseHas("access_tokens", db.Values{"name": "endless", "revoked_at": nil})
	events, err := model.Query[models.AuditEvent]().Where("action", "=", models.AuditTokenExpired).Count(client.Context())
	if err != nil || events != 1 {
		t.Fatalf("got %d events, %v", events, err)
	}
}

func TestASealedKeyDoesNotOpenUnderAnotherLabel(t *testing.T) {
	client, user, dataKey := newVault(t)
	stored := storeKey(t, client, user.Ref, dataKey, "key-one")

	moved := stored
	moved.Label = "other"

	if _, err := vault.Open(dataKey, stored.Sealed, moved.Context()); err == nil {
		t.Fatal("opened under another label")
	}
}

func TestEmailsThatDifferOnlyInCapitalsAreOneAccount(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "owner@example.com" })

	err := db.Table("users").Insert(client.Context(), db.Values{"name": "Other", "email": "Owner@Example.com"})
	if err == nil {
		t.Fatal("a second account was accepted")
	}
}
