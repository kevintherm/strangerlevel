package chat

import "time"

// keep is how many recent messages a room can resend to someone who
// reconnects. Older ones are only on the phones.
const keep = 200

// Entry is one message, numbered in the order the room accepted it.
type Entry struct {
	Seq  int
	From Seat
	ID   string // the sender's own ID for it, so a resend isn't doubled
	Text string
	At   time.Time
}

// Log numbers messages and remembers the recent ones.
type Log struct {
	entries []Entry
	last    int
}

// Add appends a message. When the sender already sent one with this ID
// (a resend after reconnecting), it returns that entry and false.
func (l *Log) Add(from Seat, id, text string, at time.Time) (Entry, bool) {
	if id != "" {
		for i := len(l.entries) - 1; i >= 0; i-- {
			if e := l.entries[i]; e.From == from && e.ID == id {
				return e, false
			}
		}
	}

	l.last++
	e := Entry{Seq: l.last, From: from, ID: id, Text: text, At: at}
	l.entries = append(l.entries, e)
	if len(l.entries) > keep {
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

// Last is the number of the newest message, 0 when there is none.
func (l *Log) Last() int { return l.last }
