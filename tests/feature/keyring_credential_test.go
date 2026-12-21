package feature_test

import (
	"bytes"
	"errors"
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/vault"
)

func storeKey(t *testing.T, client *laraveltest.Client, userRef uuid.UUID, dataKey []byte, secret string) models.Credential {
	t.Helper()
	credential, err := keyring.StoreKey(client.Context(), userRef, dataKey, models.ProviderBCN, "main", secret)
	if err != nil {
		t.Fatal(err)
	}
	return credential
}

func openKey(t *testing.T, client *laraveltest.Client, userRef uuid.UUID, dataKey []byte) string {
	t.Helper()
	secret, _, err := keyring.Key(client.Context(), userRef, dataKey, models.ProviderBCN, "main")
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

func TestStoringTheSameKeyTwiceChangesNothing(t *testing.T) {
	client, user, dataKey := newVault(t)

	first := storeKey(t, client, user.Ref, dataKey, "key-one")
	second := storeKey(t, client, user.Ref, dataKey, "key-one")

	if first.ID != second.ID || !bytes.Equal(first.Sealed, second.Sealed) {
		t.Fatal("the row changed")
	}
	client.AssertDatabaseCount("credentials", 1)
}

func TestANewKeyRevokesTheOldOne(t *testing.T) {
	client, user, dataKey := newVault(t)
	old := storeKey(t, client, user.Ref, dataKey, "key-one")

	storeKey(t, client, user.Ref, dataKey, "key-two")
	storeKey(t, client, user.Ref, dataKey, "key-two")

	if got := openKey(t, client, user.Ref, dataKey); got != "key-two" {
		t.Errorf("got %q", got)
	}
	client.AssertDatabaseCount("credentials", 2).
		AssertDatabaseMissing("credentials", db.Values{"id": old.ID, "revoked_at": nil}).
		AssertDatabaseHas("credentials", db.Values{"id": old.ID, "sealed": []byte{}})

	// Going back to an earlier key is a change like any other.
	storeKey(t, client, user.Ref, dataKey, "key-one")
	if got := openKey(t, client, user.Ref, dataKey); got != "key-one" {
		t.Errorf("got %q", got)
	}
}

func TestChangingThePasswordKeepsTheStoredKey(t *testing.T) {
	client, user, dataKey := newVault(t)
	storeKey(t, client, user.Ref, dataKey, "key-one")

	for range 2 {
		if err := keyring.ChangePassword(client.Context(), user.Ref, wrapPassword, newPassword); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := keyring.Unlock(client.Context(), user.Ref, wrapPassword); !errors.Is(err, vault.ErrOpen) {
		t.Errorf("old password: got %v", err)
	}
	unlocked, err := keyring.Unlock(client.Context(), user.Ref, newPassword)
	if err != nil {
		t.Fatal(err)
	}
	if got := openKey(t, client, user.Ref, unlocked); got != "key-one" {
		t.Errorf("got %q", got)
	}
}
