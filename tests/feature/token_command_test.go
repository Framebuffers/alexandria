package feature_test

import (
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
)

func issueToken(client *laraveltest.Client, user models.User, more ...laraveltest.CommandOption) *laraveltest.CommandResult {
	options := []laraveltest.CommandOption{
		laraveltest.Answer("Email", user.Email),
		laraveltest.Answer("Password", wrapPassword),
		laraveltest.Answer("Token name", "agent"),
	}
	return client.Command("token:issue", append(options, more...)...)
}

func activeTokenID(t *testing.T, client *laraveltest.Client, userRef uuid.UUID) int64 {
	t.Helper()
	token, err := keyring.ActiveToken(client.Context(), userRef, "agent")
	if err != nil || token == nil {
		t.Fatalf("no active token, %v", err)
	}
	return token.ID
}

func TestAnActiveTokenIsReplacedOnlyWithPermission(t *testing.T) {
	client, user, _ := newVault(t)
	issueToken(client, user).AssertSuccessful().AssertOutputContains("alx_")
	first := activeTokenID(t, client, user.Ref)
	question := "This token has never been used. Replace it?"

	issueToken(client, user, laraveltest.Answer(question, "no")).AssertSuccessful().AssertOutputMissing("alx_")
	if activeTokenID(t, client, user.Ref) != first {
		t.Fatal("the token changed without permission")
	}

	issueToken(client, user, laraveltest.Answer(question, "yes")).AssertSuccessful().AssertOutputContains("alx_")
	if activeTokenID(t, client, user.Ref) == first {
		t.Error("the token was not replaced")
	}
	client.AssertDatabaseHas("access_tokens", db.Values{"id": first, "wrapped_key": []byte{}})
}

func TestRevokingTwiceIsHarmless(t *testing.T) {
	client, user, _ := newVault(t)
	issueToken(client, user).AssertSuccessful()

	for range 2 {
		client.Command("token:revoke",
			laraveltest.Answer("Email", user.Email),
			laraveltest.Answer("Token name", "agent"),
		).AssertSuccessful()
	}

	if token, err := keyring.ActiveToken(client.Context(), user.Ref, "agent"); err != nil || token != nil {
		t.Fatalf("got %v, %v", token, err)
	}
	client.AssertDatabaseHas("access_tokens", db.Values{"user_ref": user.Ref, "wrapped_key": []byte{}})
}

func TestAnUnknownScopeIssuesNothing(t *testing.T) {
	client, _, _ := newVault(t)

	client.Command("token:issue --scopes=keys:read").AssertFailed().AssertErrorOutputContains("unknown scope")

	client.AssertDatabaseCount("access_tokens", 0)
}
