package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/tests"
)

const setupEmail = "owner@example.com"

func setupNewUser(client *laraveltest.Client, key string) *laraveltest.CommandResult {
	return client.Command("vault:setup",
		laraveltest.Answer("Email", setupEmail),
		laraveltest.Answer("Name", "Owner"),
		laraveltest.Answer("Choose a password", wrapPassword),
		laraveltest.Answer("Repeat the password", wrapPassword),
		laraveltest.Answer("BCN API key", key),
	)
}

func setupAgain(client *laraveltest.Client, password, key string) *laraveltest.CommandResult {
	return client.Command("vault:setup",
		laraveltest.Answer("Email", setupEmail),
		laraveltest.Answer("Password", password),
		laraveltest.Answer("BCN API key", key),
	)
}

func storedKey(t *testing.T, client *laraveltest.Client) string {
	t.Helper()
	user, err := usersByEmail(client, setupEmail)
	if err != nil {
		t.Fatal(err)
	}
	dataKey, err := keyring.Unlock(client.Context(), user.Ref, wrapPassword)
	if err != nil {
		t.Fatal(err)
	}
	return openKey(t, client, user.Ref, dataKey)
}

func TestSetupStoresTheKeyAndRunsTwice(t *testing.T) {
	client := tests.New(t)

	setupNewUser(client, "key-one").AssertSuccessful()
	setupAgain(client, wrapPassword, "key-one").AssertSuccessful()

	client.AssertDatabaseCount("users", 1).
		AssertDatabaseCount("key_wraps", 1).
		AssertDatabaseCount("credentials", 1)
	if got := storedKey(t, client); got != "key-one" {
		t.Errorf("got %q", got)
	}
}

func TestSetupRefusesAWrongPassword(t *testing.T) {
	client := tests.New(t)
	setupNewUser(client, "key-one").AssertSuccessful()

	client.Command("vault:setup",
		laraveltest.Answer("Email", setupEmail),
		laraveltest.Answer("Password", "a wrong guess"),
	).AssertFailed().AssertErrorOutputContains("wrong password")

	if got := storedKey(t, client); got != "key-one" {
		t.Errorf("got %q", got)
	}
}
