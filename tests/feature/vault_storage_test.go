package feature_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/database/factories"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/tests"
	"github.com/framebuffers/alexandria/vault"
)

func TestAStoredKeyOpensAgainWithThePassword(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)

	dataKey := vault.NewKey()
	wrap := models.KeyWrap{UserRef: user.Ref, Method: models.WrapPassword}
	locked, err := vault.WrapWithPassword(dataKey, wrapPassword, wrap.Context())
	if err != nil {
		t.Fatal(err)
	}
	wrap.Salt, wrap.KDFParams.V, wrap.WrappedKey = locked.Salt, locked.Params, locked.WrappedKey

	credential := models.Credential{UserRef: user.Ref, Provider: models.ProviderBCN, Label: "main", Fingerprint: "test"}
	if credential.Sealed, err = vault.Seal(dataKey, []byte(sealSecret), credential.Context()); err != nil {
		t.Fatal(err)
	}

	if err := model.Create(ctx, &wrap); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &credential); err != nil {
		t.Fatal(err)
	}

	storedWrap, err := model.Find[models.KeyWrap](ctx, wrap.ID)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := model.Find[models.Credential](ctx, credential.ID)
	if err != nil {
		t.Fatal(err)
	}

	unlocked, err := storedWrap.PasswordWrap().Unwrap(wrapPassword, storedWrap.Context())
	if err != nil {
		t.Fatal(err)
	}
	opened, err := vault.Open(unlocked, stored.Sealed, stored.Context())
	if err != nil || string(opened) != sealSecret {
		t.Fatalf("got %q, %v", opened, err)
	}
	if bytes.Contains(stored.Sealed, []byte(sealSecret)) {
		t.Fatal("the row holds the key in the clear")
	}

	for _, row := range []any{storedWrap, stored} {
		out, err := json.Marshal(row)
		if err != nil {
			t.Fatal(err)
		}
		for _, hidden := range []string{"salt", "sealed", "wrappedKey", "fingerprint", "kdf"} {
			if strings.Contains(strings.ToLower(string(out)), strings.ToLower(hidden)) {
				t.Errorf("JSON shows %s: %s", hidden, out)
			}
		}
	}
}

func TestOnlyOneActiveCredentialPerLabel(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	create := func(revokedAt *time.Time) error {
		return model.Create(client.Context(), &models.Credential{
			UserRef: user.Ref, Provider: models.ProviderBCN, Label: "main",
			Sealed: []byte("x"), Fingerprint: "test", RevokedAt: revokedAt,
		})
	}

	now := time.Now()
	for _, revokedAt := range []*time.Time{&now, &now, nil} {
		if err := create(revokedAt); err != nil {
			t.Fatal(err)
		}
	}
	client.AssertDatabaseCount("credentials", 3).
		AssertDatabaseHas("credentials", db.Values{"user_ref": user.Ref, "revoked_at": nil})

	// Last, because a refused insert spoils the test's transaction.
	if err := create(nil); err == nil {
		t.Fatal("a second active credential was accepted")
	}
}
