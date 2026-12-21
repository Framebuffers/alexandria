package vault

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// Fingerprint tells whether two values are the same without storing or decrypting them. It is keyed
// with the owner's data key, so without that key nobody can test a guess against it.
func Fingerprint(dataKey, value []byte) (string, error) {
	key, err := hkdf.Key(sha256.New, dataKey, nil, "vault: fingerprint v1", keySize)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(value)
	return hex.EncodeToString(mac.Sum(nil)), nil
}
