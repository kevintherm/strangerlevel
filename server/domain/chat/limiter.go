package chat

import "time"

const (
	burst  = 5
	refill = time.Second
)

// Limiter lets a person send a quick burst of messages, then one per
// second. Each seat in a room has its own.
type Limiter struct {
	tokens float64
	last   time.Time
}

// Allow reports whether a message sent at now may go through.
func (l *Limiter) Allow(now time.Time) bool {
	if l.last.IsZero() {
		l.tokens = burst
	} else {
		l.tokens = min(burst, l.tokens+float64(now.Sub(l.last))/float64(refill))
	}
	l.last = now

	if l.tokens < 1 {
		return false
	}
	l.tokens--

	return true
}
