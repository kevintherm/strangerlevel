package realtime

import (
	"crypto/sha256"
	"encoding/hex"
)

// Message is every frame on the socket, both ways. The web app's TypeScript
// types mirror this file; change them together.
type Message struct {
	Type   string `json:"t"`
	Device string `json:"device,omitempty"`
}

const (
	TypeHello     = "hello"
	TypePing      = "ping"
	TypePong      = "pong"
	TypeReconnect = "reconnect"
)

// fingerprint lets a phone recognise its own device ID without the server
// ever sending the ID itself, which the HttpOnly cookie keeps from scripts.
func fingerprint(device string) string {
	sum := sha256.Sum256([]byte(device))

	return hex.EncodeToString(sum[:4])
}
