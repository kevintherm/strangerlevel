package chat

import (
	"encoding/base64"
	"time"
)

const (
	// MinVoice and MaxVoice bound a voice note's length. The phone stops
	// recording at one minute; the slack covers its timer.
	MinVoice = time.Second
	MaxVoice = 62 * time.Second
	// MaxVoiceBytes bounds one encrypted voice note, AES-GCM tag included:
	// a minute of compressed audio is far smaller.
	MaxVoiceBytes = 400 << 10
	// VoiceBudget is how many bytes of voice notes a room keeps for resending
	// after a reconnect. Past it, the oldest lose their audio.
	VoiceBudget = 4 << 20
)

// ValidVoice checks an encrypted voice note: its base64 ciphertext and
// nonce, and its length in milliseconds.
func ValidVoice(cipher, iv string, ms int) bool {
	length := time.Duration(ms) * time.Millisecond
	if length < MinVoice || length > MaxVoice {
		return false
	}
	if cipher == "" || len(cipher) > base64.StdEncoding.EncodedLen(MaxVoiceBytes) {
		return false
	}
	nonce, err := base64.StdEncoding.DecodeString(iv)
	if err != nil || len(nonce) != IVBytes {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(cipher)

	return err == nil && len(raw) > TagBytes && len(raw) <= MaxVoiceBytes
}

// AddVoice appends an encrypted voice note of ms milliseconds.
func (l *Log) AddVoice(from Seat, id, cipher, iv string, ms int, at time.Time) (Entry, bool) {
	e, added := l.append(Entry{From: from, ID: id, Cipher: cipher, IV: iv, Ms: ms, At: at})
	if added {
		l.voiceBytes += len(cipher)
		l.trimVoice()
	}

	return e, added
}

// trimVoice drops the audio of the oldest voice notes until the room is
// back under VoiceBudget. Their entries stay, so the numbering has no gaps.
func (l *Log) trimVoice() {
	for i := 0; i < len(l.entries) && l.voiceBytes > VoiceBudget; i++ {
		if e := &l.entries[i]; e.Ms > 0 && e.Cipher != "" {
			l.voiceBytes -= len(e.Cipher)
			e.Cipher, e.IV = "", ""
		}
	}
}
