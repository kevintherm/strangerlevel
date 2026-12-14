// Package level is the single source of truth for the four levels and what
// each one unlocks. Like everything under domain/, it imports no framework
// code, so the rules can be tested and reused without a server.
package level

// Level is how far a conversation has climbed, from 1 to Max.
type Level int

const (
	Strangers Level = iota + 1
	Acquaintances
	Friends
	Close

	Max = Close
)

// Feature is something people can do in a chat once their level allows it.
type Feature string

const (
	Text      Feature = "text"
	Reactions Feature = "reactions"
	Voice     Feature = "voice"
	Contacts  Feature = "contacts" // saving each other as contacts
	Games     Feature = "games"
	Video     Feature = "video"
)

var unlockedAt = map[Feature]Level{
	Text:      Strangers,
	Reactions: Strangers,
	Voice:     Acquaintances,
	Contacts:  Acquaintances,
	Games:     Friends,
	Video:     Close,
}

// Allows reports whether a room at level l may use f. Unknown features are
// never allowed, so a new feature stays locked until it gets a level here.
func (l Level) Allows(f Feature) bool {
	at, ok := unlockedAt[f]

	return ok && l >= at
}

// Valid reports whether l is one of the four levels.
func (l Level) Valid() bool {
	return l >= Strangers && l <= Max
}

// Thresholds is how many counted turns (from both people combined) a room
// needs to reach each level. Strangers needs none.
var Thresholds = map[Level]int{
	Strangers:     0,
	Acquaintances: 12,
	Friends:       40,
	Close:         100,
}

// For returns the level a room is at after the given number of counted turns.
func For(turns int) Level {
	l := Strangers
	for next := Acquaintances; next <= Max; next++ {
		if turns >= Thresholds[next] {
			l = next
		}
	}

	return l
}

// Milestones a turn can reach. BeyondStep is the turn interval for small
// milestones past the top level (150, 200, 250, …).
const (
	MilestoneHalf  = "half"  // halfway to the next level
	MilestoneLevel = "level" // a new level
	MilestoneMark  = "mark"  // every BeyondStep turns past Max

	BeyondStep = 50
)

// Milestone is the milestone reached when the turn count goes from before to
// after, or "" when none was.
func Milestone(before, after int) string {
	from, to := For(before), For(after)
	if to > from {
		return MilestoneLevel
	}
	if to == Max {
		if after > Thresholds[Max] && before/BeyondStep < after/BeyondStep {
			return MilestoneMark
		}

		return ""
	}

	half := (Thresholds[to] + Thresholds[to+1]) / 2
	if before < half && after >= half {
		return MilestoneHalf
	}

	return ""
}
