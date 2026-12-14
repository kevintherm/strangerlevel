// Package stats names what the server counts each day. Only counts: never
// who, never what was said.
package stats

import (
	"fmt"
	"time"
)

const (
	ChatsStarted  = "chats_started"
	ChatsEnded    = "chats_ended"
	ChatSeconds   = "chat_seconds" // summed over ended chats, for the average
	QuickSkips    = "quick_skips"  // left within QuickSkip of the start
	AwayHeld      = "rejoin_held"  // someone dropped and their seat was held
	AwayBack      = "rejoin_back"  // they came back in time
	AwayGone      = "rejoin_gone"  // they didn't
	Blocks        = "blocks"
	Reports       = "reports"
	VoiceNotes    = "voice_notes"
	RoomsSaved    = "rooms_saved"    // carried over at a deploy
	RoomsRestored = "rooms_restored" // picked up by the new copy
	ContactsSaved = "contacts_saved"
	ContactNotes  = "contact_messages" // messages and voice notes between contacts
	Calls         = "calls"            // Lv 4 video calls picked up
	CallSeconds   = "call_seconds"     // summed over ended calls, for the average
)

// Game is the counter for Lv 3 games of kind k started.
func Game(k string) string { return "games_" + k }

// QuickSkip: leaving a chat sooner than this is a skip.
const QuickSkip = 30 * time.Second

// Day is the calendar day the counts go under, in Western Indonesia Time
// (UTC+7), where most people are.
func Day(t time.Time) string {
	return t.In(time.FixedZone("WIB", 7*60*60)).Format(time.DateOnly)
}

// Level is the counter for chats that ended at level l.
func Level(l int) string { return fmt.Sprintf("ended_at_lv%d", l) }

// Length is the counter for chats that lasted d.
func Length(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "length_under_1m"
	case d < 5*time.Minute:
		return "length_1_5m"
	case d < 15*time.Minute:
		return "length_5_15m"
	case d < 40*time.Minute:
		return "length_15_40m"
	default:
		return "length_over_40m"
	}
}

// Ended is every counter a chat adds when it ends.
func Ended(level int, lasted time.Duration, left bool) map[string]int {
	c := map[string]int{
		ChatsEnded:     1,
		ChatSeconds:    int(lasted.Seconds()),
		Level(level):   1,
		Length(lasted): 1,
	}
	if left && lasted < QuickSkip {
		c[QuickSkips] = 1
	}

	return c
}
