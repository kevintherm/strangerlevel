package chat

import "time"

// SavedTurns is Turns as written down while the server restarts.
type SavedTurns struct {
	Count   int
	Last    Seat
	LastAt  time.Time
	Started bool
}

// Save writes t down.
func (t *Turns) Save() SavedTurns {
	return SavedTurns{Count: t.count, Last: t.last, LastAt: t.lastAt, Started: t.started}
}

// RestoreTurns picks up where Save left off.
func RestoreTurns(s SavedTurns) Turns {
	return Turns{count: s.Count, last: s.Last, lastAt: s.LastAt, started: s.Started}
}

// SavedLog is Log as written down while the server restarts.
type SavedLog struct {
	Entries []Entry
	First   []Entry
	Last    int
}

// Save writes l down without voice audio, which is too big to carry over:
// those voice notes come back as ones that can't be played anymore.
func (l *Log) Save() SavedLog {
	entries := make([]Entry, len(l.entries))
	for i, e := range l.entries {
		if e.Ms > 0 {
			e.Cipher, e.IV = "", ""
		}
		entries[i] = e
	}

	return SavedLog{Entries: entries, First: l.first, Last: l.last}
}

// RestoreLog picks up where Save left off.
func RestoreLog(s SavedLog) Log {
	return Log{entries: s.Entries, first: s.First, last: s.Last}
}

// Set moves the count to n, for the admin dashboard. Who spoke last stays,
// so the next turn still needs the other person.
func (t *Turns) Set(n int) { t.count = max(0, n) }
