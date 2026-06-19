// Package credstore encrypts provider credentials at rest (LDS-5). Tokens are
// sealed with AES-256-GCM under a key from LODESTAR_CRED_KEY (base64, 32 bytes).
// Plaintext secrets never touch disk or logs. On desktop this key comes from the
// OS keychain (LDS-42); in cloud from a secrets manager.
package credstore

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"os"
)

var ErrNoKey = errors.New("credstore: LODESTAR_CRED_KEY not set or not 32 bytes (base64)")

func key() ([]byte, error) {
	raw := os.Getenv("LODESTAR_CRED_KEY")
	if raw == "" {
		return nil, ErrNoKey
	}
	k, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(k) != 32 {
		return nil, ErrNoKey
	}
	return k, nil
}

// Seal encrypts plaintext, returning base64(nonce||ciphertext).
func Seal(plaintext string) (string, error) {
	k, err := key()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ct := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ct), nil
}

// Open reverses Seal.
func Open(sealed string) (string, error) {
	k, err := key()
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("credstore: ciphertext too short")
	}
	nonce, ct := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", err
	}
	return string(pt), nil
}
