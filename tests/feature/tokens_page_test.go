package feature_test

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/vault"
)

// issue sends the form as the browser does, with every value as text, and returns the token shown.
func issue(t *testing.T, client *laraveltest.Client, form map[string]any) string {
	t.Helper()
	var token string
	client.PostJSON("/tokens", form).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Where("issued", func(issued string) bool {
			token = issued
			return strings.HasPrefix(issued, "alx_")
		})
	})
	return token
}

func TestAnIssuedTokenIsShownOnceAndOpensTheVault(t *testing.T) {
	client, dataKey := loggedIn(t)

	token := issue(t, client, map[string]any{"name": "laptop", "scopes": []string{"laws:read"}, "days": "90", "password": wrapPassword})

	client.Get("/tokens").AssertInertia("Tokens").AssertSee("laptop").AssertDontSee(token).AssertDontSee("token_hash")

	row, err := keyring.UsableToken(client.Context(), token)
	if err != nil || row == nil {
		t.Fatal("the token is not usable", err)
	}
	if got, err := vault.UnwrapWithToken(row.WrappedKey, token, row.Context()); err != nil || !bytes.Equal(got, dataKey) {
		t.Error("the token does not open the owner's data key", err)
	}
}

func TestReplacingATokenNeedsConfirmation(t *testing.T) {
	client, _ := loggedIn(t)
	form := map[string]any{"name": "laptop", "scopes": []string{"laws:read"}, "days": "0", "password": wrapPassword}
	first := issue(t, client, form)

	client.PostJSON("/tokens", form).AssertInvalid("replace")

	form["replace"] = "true"
	if second := issue(t, client, form); second == first {
		t.Error("the token did not change")
	}
}

func TestATokenNeedsANameAndKnownScopes(t *testing.T) {
	client, _ := loggedIn(t)

	client.PostJSON("/tokens", map[string]any{"days": "90", "password": wrapPassword}).AssertInvalid("name", "scopes")
	client.PostJSON("/tokens", map[string]any{"name": "x", "scopes": []string{"keys:read"}, "password": wrapPassword}).AssertInvalid("scopes")
}

func TestOnlyTheOwnerCanRevokeAToken(t *testing.T) {
	client, _ := loggedIn(t)
	token := issue(t, client, map[string]any{"name": "laptop", "scopes": []string{"laws:read"}, "days": "90", "password": wrapPassword})
	user, err := usersByEmail(client, loginEmail)
	if err != nil {
		t.Fatal(err)
	}
	row, err := keyring.ActiveToken(client.Context(), user.Ref, "laptop")
	if err != nil || row == nil {
		t.Fatal("no token", err)
	}
	path := "/tokens/" + strconv.FormatInt(row.ID, 10)

	if found, err := keyring.RevokeTokenByID(client.Context(), uuid.New(), row.ID); err != nil || found {
		t.Fatal("another user revoked it", err)
	}
	if row, err := keyring.UsableToken(client.Context(), token); err != nil || (row == nil) != false {
		t.Fatal("another user's try stopped the token", err)
	}

	client.Delete(path).AssertRedirect("/tokens")
	if row, err := keyring.UsableToken(client.Context(), token); err != nil || (row == nil) != true {
		t.Fatal("the revoked token is still usable", err)
	}
	client.Delete(path).AssertNotFound()
}

func TestIssuingATokenNeedsThePassword(t *testing.T) {
	client, _ := loggedIn(t)
	form := map[string]any{"name": "laptop", "scopes": []string{"laws:read"}, "days": "90"}

	client.PostJSON("/tokens", form).AssertInvalid("password")
	form["password"] = "a wrong guess"
	for range 4 {
		client.PostJSON("/tokens", form).AssertInvalid("password").AssertDontSee("retryAfter")
	}
	client.PostJSON("/tokens", form).AssertSee("retryAfter")

	// The count is the login's, so the right password waits too.
	form["password"] = wrapPassword
	client.PostJSON("/tokens", form).AssertSee("Too many attempts")
	client.AssertDatabaseCount("access_tokens", 0)

	client.Travel(13 * time.Second)
	issue(t, client, form)
}
