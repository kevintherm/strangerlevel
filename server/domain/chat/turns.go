// Package chat holds the rules of one conversation: what counts as a turn,
// how fast people may send, and the numbered log that makes rejoining
// lossless. Pure Go, like all of domain/.
package chat

import (
	"strings"
	"time"
	"unicode/utf8"

	"app/domain/level"
)

// Seat is one of the two people in a room: 0 or 1.
type Seat int

// Other is the seat across the table.
func (s Seat) Other() Seat { return 1 - s }

const (
	// MinTurnLength keeps "k" or "?" from counting as a turn.
	MinTurnLength = 2
	// TurnGap is the shortest time between two counted turns.
	TurnGap = 3 * time.Second
	// MaxLength is the longest message accepted, in characters.
	MaxLength = 1000
	// HoldFor is how long a dropped person's seat is kept for them.
	HoldFor = 5 * time.Minute
)

// Turns counts the back-and-forth that levels a room up. A message counts
// only when it answers the other person: one side talking alone never
// levels up.
type Turns struct {
	count   int
	last    Seat
	lastAt  time.Time
	started bool
}

// Record reports whether a message from seat at time at counts as a turn.
func (t *Turns) Record(from Seat, text string, at time.Time) bool {
	return t.RecordLength(from, utf8.RuneCountInString(strings.TrimSpace(text)), at)
}

// RecordLength reports whether a message of length runes counts as a turn.
// Used for encrypted messages whose text the server cannot read.
func (t *Turns) RecordLength(from Seat, length int, at time.Time) bool {
	if t.started && from == t.last {
		return false
	}
	if length < MinTurnLength {
		return false
	}
	if t.started && at.Sub(t.lastAt) < TurnGap {
		return false
	}

	t.count++
	t.last, t.lastAt, t.started = from, at, true

	return true
}

// Count is the number of counted turns so far.
func (t *Turns) Count() int { return t.count }

// Level is the room's level for the turns counted so far.
func (t *Turns) Level() level.Level { return level.For(t.count) }

// Start is the turn count the current level (or 50-turn span past Max) began at.
func (t *Turns) Start() int {
	if t.Level() == level.Max {
		return (t.count / level.BeyondStep) * level.BeyondStep
	}

	return level.Thresholds[t.Level()]
}

// Next is the turn count that reaches the next level, or the next multiple of
// level.BeyondStep past Max.
func (t *Turns) Next() int {
	l := t.Level()
	if l == level.Max {
		return t.Start() + level.BeyondStep
	}

	return level.Thresholds[l+1]
}

// ValidText reports whether text may be sent at all.
func ValidText(text string) bool {
	n := utf8.RuneCountInString(text)

	return strings.TrimSpace(text) != "" && n <= MaxLength && utf8.ValidString(text)
}
