// Package mood holds what people pick on the home screen before looking,
// and who they meet because of it. Pure Go, like all of domain/.
package mood

import "time"

// Mood is what someone is in the mood to talk about.
type Mood string

const (
	Any   Mood = "any" // matches everyone; the default
	Chill Mood = "chill"
	Deep  Mood = "deep"
	Vent  Mood = "vent"
	Flirt Mood = "flirt"
)

// All is every mood, in the home screen's order.
var All = []Mood{Any, Chill, Deep, Vent, Flirt}

// Patience is how long someone waits for their own mood before meeting
// anyone: with few people online, a strict match could mean no match.
const Patience = 10 * time.Second

// Parse reads a mood from a phone. An empty one is Any.
func Parse(s string) (Mood, bool) {
	if s == "" {
		return Any, true
	}
	for _, m := range All {
		if string(m) == s {
			return m, true
		}
	}

	return "", false
}

// Same reports whether a and b want the same chat: equal, or either is Any.
func Same(a, b Mood) bool {
	return a == b || a == Any || b == Any
}

// Fits reports whether two people should meet, given how long the one who
// came first has waited.
func Fits(a, b Mood, waited, patience time.Duration) bool {
	return Same(a, b) || waited >= patience
}

// Widened reports whether someone in mood a met b only because they waited
// past Patience, not for their mood. Their phone tells them so.
func Widened(a, b Mood) bool {
	return a != Any && !Same(a, b)
}
