// Package vault keeps secrets that only their owner can unlock.
package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
)

const keySize = 32 // AES-256

// ErrOpen does not say why opening failed, so a caller cannot probe the difference.
var ErrOpen = errors.New("vault: cannot open")

// NewKey returns a new random data key.
func NewKey() []byte {
	key := make([]byte, keySize)
	rand.Read(key) // never fails: crypto/rand stops the program instead
	return key
}

// Seal encrypts plaintext under key. context says what the value is and whose, such as
// "credential:42:bcn". It is not stored or secret, but Open needs the same one.
func Seal(key, plaintext []byte, context string) ([]byte, error) {
	aead, err := newAEAD(key)
	if err != nil {
		return nil, err
	}
	return aead.Seal(nil, nil, plaintext, []byte(context)), nil
}

// Open returns what Seal encrypted.
func Open(key, sealed []byte, context string) ([]byte, error) {
	aead, err := newAEAD(key)
	if err != nil {
		return nil, err
	}
	plaintext, err := aead.Open(nil, nil, sealed, []byte(context))
	if err != nil {
		return nil, ErrOpen
	}
	return plaintext, nil
}

// newAEAD builds AES-256-GCM with a fresh random nonce on every Seal, kept in front of the output.
func newAEAD(key []byte) (cipher.AEAD, error) {
	if len(key) != keySize {
		return nil, errors.New("vault: key must be 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}
