package chat

import "time"

// keep is how many recent messages a room can resend to someone who
// reconnects. Older ones are only on the phones.
const keep = 200

// Plain is how many messages a chat sends before end-to-end encryption
// starts. Only these can go with a report.
const Plain = 6

// Entry is one message, numbered in the order the room accepted it.
type Entry struct {
	Seq    int
	From   Seat
	ID     string // the sender's own ID for it, so a resend isn't doubled
	Text   string // set for the first Plain messages
	Cipher string // base64 AES-GCM ciphertext once E2E starts
	IV     string // base64 12-byte AES-GCM nonce
	Ms     int    // set for a voice note: its length; Cipher is its audio
	Re     int    // the earlier message this one replies to, or 0
	At     time.Time
	Reacts [2]Reaction // by seat
}

// Log numbers messages and remembers the recent ones.
type Log struct {
	entries    []Entry
	first      []Entry // the first Plain messages, kept for a report
	last       int
	voiceBytes int // voice audio still kept, see VoiceBudget
}

// Add appends a plaintext message. When the sender already sent one with
// this ID (a resend after reconnecting), it returns that entry and false.
func (l *Log) Add(from Seat, id, text string, at time.Time) (Entry, bool) {
	return l.append(Entry{From: from, ID: id, Text: text, At: at})
}

// AddCipher appends an encrypted message. Encrypted entries never enter First.
func (l *Log) AddCipher(from Seat, id, cipher, iv string, at time.Time) (Entry, bool) {
	return l.append(Entry{From: from, ID: id, Cipher: cipher, IV: iv, At: at})
}

// Before returns the remembered messages numbered seq or below.
func (l *Log) Before(seq int) []Entry {
	for i, e := range l.entries {
		if e.Seq > seq {
			return l.entries[:i]
		}
	}

	return l.entries
}

// Find returns an earlier message from seat with id, if it is still remembered.
func (l *Log) Find(from Seat, id string) (Entry, bool) {
	if id == "" {
		return Entry{}, false
	}
	for i := len(l.entries) - 1; i >= 0; i-- {
		if prev := l.entries[i]; prev.From == from && prev.ID == id {
			return prev, true
		}
	}

	return Entry{}, false
}

func (l *Log) append(e Entry) (Entry, bool) {
	if prev, ok := l.Find(e.From, e.ID); ok {
		return prev, false
	}

	l.last++
	e.Seq = l.last
	l.entries = append(l.entries, e)
	if e.Cipher == "" && len(l.first) < Plain {
		l.first = append(l.first, e)
	}
	if len(l.entries) > keep {
		for _, old := range l.entries[:len(l.entries)-keep] {
			if old.Ms > 0 {
				l.voiceBytes -= len(old.Cipher)
			}
		}
		l.entries = l.entries[len(l.entries)-keep:]
	}

	return e, true
}

// After returns the remembered messages numbered above seq.
func (l *Log) After(seq int) []Entry {
	for i, e := range l.entries {
		if e.Seq > seq {
			return l.entries[i:]
		}
	}

	return nil
}

// First returns the chat's first Plain messages.
func (l *Log) First() []Entry { return l.first }

// Last is the number of the newest message, 0 when there is none.
func (l *Log) Last() int { return l.last }
