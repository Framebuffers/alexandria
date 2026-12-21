package feature_test

import (
	"bytes"
	"errors"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/framebuffers/alexandria/database/factories"
	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/tests"
	"github.com/framebuffers/alexandria/vault"
)

const newPassword = "another long passphrase"

func newVault(t *testing.T) (*laraveltest.Client, models.User, []byte) {
	t.Helper()
	client := tests.New(t)
	user := client.Create(factories.User)

	dataKey, err := keyring.Create(client.Context(), user.Ref, wrapPassword)
	if err != nil {
		t.Fatal(err)
	}
	return client, user, dataKey
}

func TestCreatingAVaultTwiceKeepsTheFirst(t *testing.T) {
	client, user, first := newVault(t)

	second, err := keyring.Create(client.Context(), user.Ref, wrapPassword)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatalf("got another data key, %v", err)
	}
	if _, err := keyring.Create(client.Context(), user.Ref, "a wrong guess"); !errors.Is(err, vault.ErrOpen) {
		t.Errorf("wrong password: got %v", err)
	}
	client.AssertDatabaseCount("key_wraps", 1)
}

func TestChangingThePasswordTwiceKeepsTheDataKey(t *testing.T) {
	client, user, dataKey := newVault(t)

	for range 2 {
		if err := keyring.ChangePassword(client.Context(), user.Ref, wrapPassword, newPassword); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := keyring.Unlock(client.Context(), user.Ref, wrapPassword); !errors.Is(err, vault.ErrOpen) {
		t.Errorf("old password: got %v", err)
	}
	unlocked, err := keyring.Unlock(client.Context(), user.Ref, newPassword)
	if err != nil || !bytes.Equal(unlocked, dataKey) {
		t.Fatalf("got another data key, %v", err)
	}
	client.AssertDatabaseCount("key_wraps", 1)
}

func TestAWrongCurrentPasswordChangesNothing(t *testing.T) {
	client, user, _ := newVault(t)

	err := keyring.ChangePassword(client.Context(), user.Ref, "a wrong guess", newPassword)
	if !errors.Is(err, vault.ErrOpen) {
		t.Fatalf("got %v", err)
	}
	if _, err := keyring.Unlock(client.Context(), user.Ref, wrapPassword); err != nil {
		t.Errorf("the password changed: %v", err)
	}
}
