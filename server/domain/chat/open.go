package chat

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
)

// RoomKeyBytes is the length of a room's AES-256-GCM key.
const RoomKeyBytes = 32

// RoomKey decodes a base64 room key, as a phone hands it over once the two
// saved each other.
func RoomKey(k string) ([]byte, bool) {
	if len(k) > 64 {
		return nil, false
	}
	raw, err := base64.StdEncoding.DecodeString(k)

	return raw, err == nil && len(raw) == RoomKeyBytes
}

// Open decrypts what a phone sealed with the room key: AES-256-GCM, the room
// ID as additional data. It reports false for a wrong key or a broken box.
func Open(key []byte, room, sealed, iv string) ([]byte, bool) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, false
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, false
	}
	nonce, err := base64.StdEncoding.DecodeString(iv)
	if err != nil || len(nonce) != gcm.NonceSize() {
		return nil, false
	}
	raw, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil {
		return nil, false
	}
	plain, err := gcm.Open(nil, nonce, raw, []byte(room))

	return plain, err == nil
}
