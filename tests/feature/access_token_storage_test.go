package feature_test

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/vault"
)

func TestAStoredTokenIsFoundByItsHashAndOpensTheDataKey(t *testing.T) {
	client, user, dataKey := newVault(t)
	ctx := client.Context()

	token := vault.NewToken()
	row := models.AccessToken{UserRef: user.Ref, Name: "agent", TokenHash: vault.HashToken(token)}
	row.Scopes.V = []models.Scope{models.ScopeLawsRead}
	var err error
	if row.WrappedKey, err = vault.WrapWithToken(dataKey, token, row.Context()); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &row); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[models.AccessToken]().Where("token_hash", "=", vault.HashToken(token)).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	unlocked, err := vault.UnwrapWithToken(stored.WrappedKey, token, stored.Context())
	if err != nil || !bytes.Equal(unlocked, dataKey) {
		t.Fatalf("got another data key, %v", err)
	}
	if !slices.Equal(stored.Scopes.V, row.Scopes.V) {
		t.Errorf("scopes: got %v", stored.Scopes.V)
	}

	out, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	for _, hidden := range []string{"hash", "wrapped"} {
		if strings.Contains(strings.ToLower(string(out)), hidden) {
			t.Errorf("JSON shows %s: %s", hidden, out)
		}
	}
}

func TestOnlyOneActiveTokenPerName(t *testing.T) {
	client, user, _ := newVault(t)

	create := func(hash string, revokedAt *time.Time) error {
		return model.Create(client.Context(), &models.AccessToken{
			UserRef: user.Ref, Name: "agent", TokenHash: hash, WrappedKey: []byte("x"), RevokedAt: revokedAt,
		})
	}

	now := time.Now()
	if err := create("revoked", &now); err != nil {
		t.Fatal(err)
	}
	if err := create("active", nil); err != nil {
		t.Fatal(err)
	}
	// Last, because a refused insert spoils the test's transaction.
	if err := create("second", nil); err == nil {
		t.Fatal("a second active token with the same name was accepted")
	}
}
