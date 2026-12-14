package chat

import (
	"strings"
	"unicode/utf8"
)

// MaxReactBytes bounds a reaction's plaintext: one emoji, in UTF-8. The
// longest are ZWJ sequences and subdivision flags, up to ~35 bytes.
const MaxReactBytes = 64

// Reaction is one person's reaction to a message, encrypted on the phone.
// The server never knows which emoji it is.
type Reaction struct {
	Cipher string
	IV     string
}

// ValidReact reports whether cipher and iv can be a reaction. Both empty
// takes a reaction back.
func ValidReact(cipher, iv string) bool {
	if cipher == "" && iv == "" {
		return true
	}
	n, ok := ValidCipher(cipher, iv)

	return ok && n <= MaxReactBytes
}

// React sets from's reaction to message seq, while it is remembered. Each
// person has one reaction per message; a new one replaces it.
func (l *Log) React(seq int, from Seat, r Reaction) (Entry, bool) {
	for i := range l.entries {
		if l.entries[i].Seq == seq {
			l.entries[i].Reacts[from] = r
			return l.entries[i], true
		}
	}

	return Entry{}, false
}

// Reacted reports whether anyone reacted to e.
func (e Entry) Reacted() bool {
	return e.Reacts[0].Cipher != "" || e.Reacts[1].Cipher != ""
}

// ValidEmoji reports whether text can be a reaction in a contact's chat,
// which isn't encrypted: one emoji, at most MaxReactBytes of UTF-8.
func ValidEmoji(text string) bool {
	return text != "" && len(text) <= MaxReactBytes && utf8.ValidString(text) && !strings.ContainsAny(text, " \t\n")
}
