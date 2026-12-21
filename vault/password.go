package vault

import (
	"crypto/rand"

	"golang.org/x/crypto/argon2"
)

const saltSize = 16

// Argon2Params say how expensive a password guess is. They are stored with each wrap, so they can
// be raised later without breaking the wraps already made.
type Argon2Params struct {
	Time    uint32 `json:"time"`
	Memory  uint32 `json:"memory"` // KiB
	Threads uint8  `json:"threads"`
}

// defaultParams is RFC 9106's second recommended choice: 3 passes over 64 MiB.
var defaultParams = Argon2Params{Time: 3, Memory: 64 * 1024, Threads: 4}

// PasswordWrap is a data key locked with a password. Everything in it may be stored.
type PasswordWrap struct {
	Salt       []byte
	Params     Argon2Params
	WrappedKey []byte
}

// WrapWithPassword locks dataKey with password. context works as in Seal.
func WrapWithPassword(dataKey []byte, password, context string) (PasswordWrap, error) {
	wrap := PasswordWrap{Salt: make([]byte, saltSize), Params: defaultParams}
	rand.Read(wrap.Salt)

	var err error
	wrap.WrappedKey, err = Seal(wrap.passwordKey(password), dataKey, context)
	return wrap, err
}

// Unwrap returns the data key. A wrong password is ErrOpen.
func (w PasswordWrap) Unwrap(password, context string) ([]byte, error) {
	// argon2 panics on zero passes or threads, which only a damaged row could hold.
	if w.Params.Time == 0 || w.Params.Threads == 0 {
		return nil, ErrOpen
	}
	return Open(w.passwordKey(password), w.WrappedKey, context)
}

// passwordKey stretches the password into the key that locks the data key. It is never stored.
func (w PasswordWrap) passwordKey(password string) []byte {
	p := w.Params
	return argon2.IDKey([]byte(password), w.Salt, p.Time, p.Memory, p.Threads, keySize)
}
