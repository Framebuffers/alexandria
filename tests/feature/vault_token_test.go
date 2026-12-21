package feature_test

import (
	"bytes"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"github.com/framebuffers/alexandria/vault"
)

const tokenContext = "token:7"

func mustWrapWithToken(t *testing.T, dataKey []byte, token string) []byte {
	t.Helper()
	wrapped, err := vault.WrapWithToken(dataKey, token, tokenContext)
	if err != nil {
		t.Fatal(err)
	}
	return wrapped
}

func TestNewTokensAreMarkedAndNeverRepeat(t *testing.T) {
	first, second := vault.NewToken(), vault.NewToken()

	if !strings.HasPrefix(first, "alx_") || len(first) != 47 {
		t.Fatalf("unexpected shape, length %d", len(first))
	}
	if first == second {
		t.Fatal("the same token twice")
	}
}

func TestATokenUnwrapsTheDataKey(t *testing.T) {
	dataKey, token := vault.NewKey(), vault.NewToken()
	wrapped := mustWrapWithToken(t, dataKey, token)

	got, err := vault.UnwrapWithToken(wrapped, token, tokenContext)
	if err != nil || !bytes.Equal(got, dataKey) {
		t.Fatalf("got a different key, %v", err)
	}
}

func TestAnotherTokenOrRowCannotUnwrap(t *testing.T) {
	token := vault.NewToken()
	wrapped := mustWrapWithToken(t, vault.NewKey(), token)

	if _, err := vault.UnwrapWithToken(wrapped, vault.NewToken(), tokenContext); !errors.Is(err, vault.ErrOpen) {
		t.Errorf("another token: got %v", err)
	}
	if _, err := vault.UnwrapWithToken(wrapped, token, "token:8"); !errors.Is(err, vault.ErrOpen) {
		t.Errorf("another row: got %v", err)
	}
}

// What a stolen database holds, the hash and the wrap, must not be enough.
func TestTheStoredHashCannotUnwrap(t *testing.T) {
	token := vault.NewToken()
	wrapped := mustWrapWithToken(t, vault.NewKey(), token)
	hash := vault.HashToken(token)

	raw, err := hex.DecodeString(hash)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vault.Open(raw, wrapped, tokenContext); !errors.Is(err, vault.ErrOpen) {
		t.Errorf("the hash as a key: got %v", err)
	}
	if _, err := vault.UnwrapWithToken(wrapped, hash, tokenContext); !errors.Is(err, vault.ErrOpen) {
		t.Errorf("the hash as a token: got %v", err)
	}
}
