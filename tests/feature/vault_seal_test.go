package feature_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/framebuffers/alexandria/vault"
)

const (
	sealSecret  = "not-a-real-bcn-key"
	sealContext = "credential:42:bcn"
)

func mustSeal(t *testing.T, key []byte) []byte {
	t.Helper()
	sealed, err := vault.Seal(key, []byte(sealSecret), sealContext)
	if err != nil {
		t.Fatal(err)
	}
	return sealed
}

func TestSealHidesTheSecretAndOpenReturnsIt(t *testing.T) {
	key := vault.NewKey()
	sealed := mustSeal(t, key)

	if bytes.Contains(sealed, []byte(sealSecret)) {
		t.Fatal("the sealed value holds the secret")
	}
	got, err := vault.Open(key, sealed, sealContext)
	if err != nil || string(got) != sealSecret {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestSealingTheSameSecretTwiceDiffers(t *testing.T) {
	key := vault.NewKey()

	if bytes.Equal(mustSeal(t, key), mustSeal(t, key)) {
		t.Fatal("the same nonce was used twice")
	}
}

func TestOpenRefusesAnythingThatChanged(t *testing.T) {
	key := vault.NewKey()
	sealed := mustSeal(t, key)

	tampered := bytes.Clone(sealed)
	tampered[len(tampered)-1] ^= 1

	for name, attempt := range map[string]struct {
		key, sealed []byte
		context     string
	}{
		"another key":        {vault.NewKey(), sealed, sealContext},
		"one flipped bit":    {key, tampered, sealContext},
		"cut short":          {key, sealed[:10], sealContext},
		"another user's row": {key, sealed, "credential:43:bcn"},
	} {
		if _, err := vault.Open(attempt.key, attempt.sealed, attempt.context); !errors.Is(err, vault.ErrOpen) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestSealRefusesAShortKey(t *testing.T) {
	if _, err := vault.Seal(make([]byte, 16), []byte(sealSecret), sealContext); err == nil {
		t.Fatal("want an error")
	}
}
