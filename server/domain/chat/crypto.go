package chat

import "encoding/base64"

const (
	// KeyBytes is the length of an uncompressed P-256 public key (0x04 || X || Y).
	KeyBytes = 65
	// IVBytes is the length of an AES-GCM nonce.
	IVBytes = 12
	// TagBytes is the length of an AES-GCM authentication tag.
	TagBytes = 16
	// MaxCipherBytes bounds an encrypted message to MaxLength UTF-8 runes plus tag.
	MaxCipherBytes = MaxLength*4 + TagBytes
)

// ValidKey reports whether k is a base64-encoded uncompressed P-256 public key.
func ValidKey(k string) bool {
	if k == "" || len(k) > 128 {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(k)

	return err == nil && len(raw) == KeyBytes && raw[0] == 0x04
}

// ValidCipher checks an encrypted message's base64 ciphertext and nonce, and
// returns the plaintext byte length (excluding the AES-GCM tag).
func ValidCipher(cipher, iv string) (int, bool) {
	if cipher == "" || iv == "" || len(iv) > 32 || len(cipher) > base64.StdEncoding.EncodedLen(MaxCipherBytes) {
		return 0, false
	}
	nonce, err := base64.StdEncoding.DecodeString(iv)
	if err != nil || len(nonce) != IVBytes {
		return 0, false
	}
	raw, err := base64.StdEncoding.DecodeString(cipher)
	if err != nil || len(raw) <= TagBytes || len(raw) > MaxCipherBytes {
		return 0, false
	}

	return len(raw) - TagBytes, true
}

// EffectiveLength bounds a client-reported rune count by the ciphertext's
// plaintext byte length (in UTF-8, runes can never exceed bytes).
func EffectiveLength(reported, plainBytes int) int {
	if reported <= 0 || plainBytes <= 0 {
		return 0
	}
	if reported > plainBytes {
		return plainBytes
	}

	return reported
}
