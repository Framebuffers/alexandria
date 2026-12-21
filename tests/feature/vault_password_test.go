package feature_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/framebuffers/alexandria/vault"
)

const (
	wrapPassword = "a long test passphrase"
	wrapContext  = "wrap:42:password"
)

func mustWrap(t *testing.T, dataKey []byte) vault.PasswordWrap {
	t.Helper()
	wrap, err := vault.WrapWithPassword(dataKey, wrapPassword, wrapContext)
	if err != nil {
		t.Fatal(err)
	}
	return wrap
}

func TestThePasswordUnwrapsTheDataKey(t *testing.T) {
	dataKey := vault.NewKey()
	wrap := mustWrap(t, dataKey)

	if bytes.Contains(wrap.WrappedKey, dataKey) {
		t.Fatal("the wrap holds the data key")
	}
	got, err := wrap.Unwrap(wrapPassword, wrapContext)
	if err != nil || !bytes.Equal(got, dataKey) {
		t.Fatalf("got a different key, %v", err)
	}
}

func TestTheSamePasswordGetsANewSaltEachTime(t *testing.T) {
	dataKey := vault.NewKey()
	first, second := mustWrap(t, dataKey), mustWrap(t, dataKey)

	if bytes.Equal(first.Salt, second.Salt) {
		t.Fatal("the same salt was used twice")
	}
}

func TestUnwrapRefusesAWrongPasswordOrAChangedWrap(t *testing.T) {
	wrap := mustWrap(t, vault.NewKey())

	otherSalt := wrap
	otherSalt.Salt = make([]byte, len(wrap.Salt))
	otherSettings := wrap
	otherSettings.Params.Time++
	broken := wrap
	broken.Params.Time = 0

	for name, attempt := range map[string]struct {
		wrap              vault.PasswordWrap
		password, context string
	}{
		"wrong password":     {wrap, "a wrong guess", wrapContext},
		"another salt":       {otherSalt, wrapPassword, wrapContext},
		"zero passes":        {broken, wrapPassword, wrapContext},
		"another user's row": {wrap, wrapPassword, "wrap:43:password"},
		"other settings":     {otherSettings, wrapPassword, wrapContext},
	} {
		if _, err := attempt.wrap.Unwrap(attempt.password, attempt.context); !errors.Is(err, vault.ErrOpen) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

// Changing the password locks the same data key again, so what it sealed stays readable.
func TestANewPasswordKeepsTheSealedSecret(t *testing.T) {
	dataKey := vault.NewKey()
	sealed := mustSeal(t, dataKey)

	wrap, err := vault.WrapWithPassword(dataKey, "a new passphrase", wrapContext)
	if err != nil {
		t.Fatal(err)
	}
	unwrapped, err := wrap.Unwrap("a new passphrase", wrapContext)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := vault.Open(unwrapped, sealed, sealContext); err != nil || string(got) != sealSecret {
		t.Fatalf("got %q, %v", got, err)
	}
}
