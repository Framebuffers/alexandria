package vault

import (
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// tokenPrefix makes a leaked token easy to recognise, for people and for secret scanners.
const tokenPrefix = "alx_"

// NewToken returns a new API token. It is shown to its owner once and never stored.
func NewToken() string {
	secret := make([]byte, keySize)
	rand.Read(secret)
	return tokenPrefix + base64.RawURLEncoding.EncodeToString(secret)
}

// HashToken is what the database stores to find a token's row. A token is 256 random bits, so
// nobody can guess it, and a fast hash is enough. A password would need Argon2.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// WrapWithToken locks dataKey with the token. context works as in Seal.
func WrapWithToken(dataKey []byte, token, context string) ([]byte, error) {
	key, err := tokenKey(token)
	if err != nil {
		return nil, err
	}
	return Seal(key, dataKey, context)
}

// UnwrapWithToken returns the data key. A wrong token is ErrOpen.
func UnwrapWithToken(wrapped []byte, token, context string) ([]byte, error) {
	key, err := tokenKey(token)
	if err != nil {
		return nil, err
	}
	return Open(key, wrapped, context)
}

// tokenKey derives the key that locks the data key. It is a different function from HashToken,
// so the stored hash cannot be turned into it.
func tokenKey(token string) ([]byte, error) {
	return hkdf.Key(sha256.New, []byte(token), nil, "vault: token wrap v1", keySize)
}
