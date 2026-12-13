package realtime

import (
	"crypto/sha256"
	"encoding/hex"
)

// Message is every frame on the socket, both ways. The web app's
// web/src/lib/realtime/protocol.ts mirrors this file; change them together.
type Message struct {
	Type      string  `json:"t"`
	Device    string  `json:"device,omitempty"`
	ID        string  `json:"id,omitempty"`        // the sender's own ID for a message
	Room      string  `json:"room,omitempty"`      // random ID for this chat, sent in room
	Key       string  `json:"key,omitempty"`       // base64 uncompressed P-256 public key
	Text      string  `json:"text,omitempty"`      // plaintext message (first chat.Plain messages)
	Cipher    string  `json:"cipher,omitempty"`    // base64 AES-GCM ciphertext after chat.Plain
	IV        string  `json:"iv,omitempty"`        // base64 12-byte AES-GCM nonce
	Len       int     `json:"len,omitempty"`       // trimmed rune length of an encrypted message
	Ms        int     `json:"ms,omitempty"`        // a voice note's length; cipher is its audio
	Seq       int     `json:"seq,omitempty"`       // a message's number in its room
	After     int     `json:"after,omitempty"`     // resume: the last seq the phone has
	From      string  `json:"from,omitempty"`      // "me" or "them"
	At        int64   `json:"at,omitempty"`        // Unix milliseconds
	Level     int     `json:"level,omitempty"`     // the room's level
	Turns     int     `json:"turns,omitempty"`     // counted turns so far
	Next      int     `json:"next,omitempty"`      // turns that reach the next level
	Country   string  `json:"country,omitempty"`   // the partner's country code
	Until     int64   `json:"until,omitempty"`     // the partner's seat is held until
	Reason    string  `json:"reason,omitempty"`    // why a chat ended or a message failed
	Start     int     `json:"start,omitempty"`     // room, xp: the turn count this level began at
	Milestone string  `json:"milestone,omitempty"` // xp: "half" or "level"
	Reacts    []React `json:"reacts,omitempty"`    // msg: the reactions it has so far
	Mood      string  `json:"mood,omitempty"`      // find: what to talk about (mood.Mood); empty is any
	Re        int     `json:"re,omitempty"`        // say, voice, msg: the seq of the message it replies to
	Wide      bool    `json:"wide,omitempty"`      // waiting, room: no one in your mood, so anyone
}

// React is one person's encrypted reaction, inside a msg.
type React struct {
	From   string `json:"from"`
	Cipher string `json:"cipher"`
	IV     string `json:"iv"`
}

// Phone to server.
const (
	TypePing   = "ping"
	TypeFind   = "find"   // look for a stranger: mood
	TypeCancel = "cancel" // stop looking
	TypeSay    = "say"    // send a message: id, text (or cipher, iv, len), re
	TypeVoice  = "voice"  // send a voice note from Lv 2: id, cipher, iv, ms, re
	TypeKey    = "key"    // share this phone's ECDH public key: key
	TypeReact  = "react"  // react to message seq: cipher, iv (both empty takes it back)
	TypeResume = "resume" // after reconnecting: after
	TypeLeave  = "leave"  // end the chat on purpose
	TypeBlock  = "block"  // end the chat and never meet again; also after it ended
	TypeReport = "report" // block, plus a report: reason
)

// Server to phone.
const (
	TypeHello     = "hello"
	TypePong      = "pong"
	TypeReconnect = "reconnect" // the server is restarting: reconnect now
	TypeReplaced  = "replaced"  // this device opened the app in another tab
	TypeWaiting   = "waiting"   // in the queue; again with wide once it opens to anyone
	TypeRoom      = "room"      // the chat's state, on match and on reconnect
	TypeMsg       = "msg"       // a message: seq, from, id (own only), text or cipher, ms (voice), at
	TypeXP        = "xp"        // level, turns, next, milestone
	TypeReacted   = "react"     // seq, from, cipher, iv: a reaction set or taken back
	TypeAway      = "away"      // the partner dropped; held until
	TypeBack      = "back"      // the partner is back
	TypeEnded     = "ended"     // reason: left, gone, self, blocked or reported
	TypeBanned    = "banned"    // in reply to find: until
	TypeError     = "error"     // reason: invalid, slow-down or no-room; id
)

// Reasons.
const (
	EndedLeft = "left" // the partner ended it
	EndedGone = "gone" // the partner didn't come back in time
	EndedSelf = "self" // you ended it

	// You blocked or reported them. Their partner only ever hears "left".
	EndedBlocked  = "blocked"
	EndedReported = "reported"

	ErrInvalid  = "invalid"
	ErrSlowDown = "slow-down"
	ErrEncrypt  = "encrypt"  // past chat.Plain: encrypt the message and resend
	ErrFiltered = "filtered" // held back before encryption starts (links, phones, @handles, m/f)
)

// fingerprint lets a phone recognise its own device ID without the server
// ever sending the ID itself, which the HttpOnly cookie keeps from scripts.
func fingerprint(device string) string {
	sum := sha256.Sum256([]byte(device))

	return hex.EncodeToString(sum[:4])
}
