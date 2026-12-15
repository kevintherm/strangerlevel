// Package call holds the rules of the Lv 4 video call: who asked, whether it
// rings or is live, and the calls a chat already had. The video itself goes
// phone to phone; the server only passes on what the phones say to connect.
package call

import (
	"time"

	"app/domain/chat"
)

// State is where a call stands.
type State string

const (
	None    State = ""
	Ringing State = "ringing"
	Live    State = "live"
)

const (
	// RingFor is how long a call rings before it counts as missed.
	RingFor = 30 * time.Second
	// MaxDuration is the silent safety cap for a live call, so forgotten or
	// asleep calls never hold TURN relay bandwidth or ports indefinitely.
	MaxDuration = 6 * time.Hour
	// MaxSignal is the longest message, in bytes, one phone may pass to the
	// other to connect: an offer, an answer or a network candidate.
	MaxSignal = 16 << 10
	// MaxSignals is how many of them a connection may take, so a broken
	// phone can't flood the other.
	MaxSignals = 400
	// MaxPast is how many finished calls a chat keeps as cards.
	MaxPast = 20
)

// Past is a call that happened: the message it came after, and its length.
type Past struct {
	After int
	Ms    int
}

// Call is the call of one chat. Its zero value is no call.
type Call struct {
	State State
	Audio bool      // true for audio-only live voice during an Adu game
	From  chat.Seat // who asked; that phone makes the offer
	At    time.Time // ringing: when it started; live: when it was picked up
	// Gen counts the connections a live call has had. A phone that reloads
	// or loses the connection asks for a new one, and both start over.
	Gen     int
	signals int
	Past    []Past
}

// Ask starts ringing from seat from. If the other was already ringing, the
// two asks meet and the call goes live.
func (c *Call) Ask(from chat.Seat, now time.Time) bool {
	return c.ask(from, false, now)
}

// AskAudio starts an audio-only live voice request during an Adu game.
func (c *Call) AskAudio(from chat.Seat, now time.Time) bool {
	return c.ask(from, true, now)
}

func (c *Call) ask(from chat.Seat, audio bool, now time.Time) bool {
	switch {
	case c.State == None:
		c.State, c.Audio, c.From, c.At = Ringing, audio, from, now
		return true
	case c.State == Ringing && c.Audio == audio && c.From != from:
		c.pickUp(now)
		return true
	}

	return false
}

// Answer is the other's yes or no to a ringing call.
func (c *Call) Answer(s chat.Seat, yes bool, now time.Time) bool {
	if c.State != Ringing || c.From == s {
		return false
	}
	if yes {
		c.pickUp(now)
	} else {
		c.State = None
	}

	return true
}

// Cancel takes back your own ask while it rings.
func (c *Call) Cancel(s chat.Seat) bool {
	if c.State != Ringing || c.From != s {
		return false
	}
	c.State = None

	return true
}

// Missed ends a call nobody picked up in time.
func (c *Call) Missed(now time.Time) bool {
	if c.State != Ringing || now.Before(c.At.Add(RingFor)) {
		return false
	}
	c.State = None

	return true
}

// OverLimit reports whether a live call has reached MaxDuration.
func (c *Call) OverLimit(now time.Time) bool {
	return c.State == Live && !now.Before(c.At.Add(MaxDuration))
}

// End hangs up a live call, written down after message after, and returns
// how long it lasted. A ringing call just stops.
func (c *Call) End(after int, now time.Time) (time.Duration, bool) {
	switch c.State {
	case Ringing:
		c.State = None
		return 0, true
	case Live:
		d := now.Sub(c.At)
		audio := c.Audio
		c.State, c.Audio = None, false
		if !audio {
			c.Past = append(c.Past, Past{After: after, Ms: int(d.Milliseconds())})
			if len(c.Past) > MaxPast {
				c.Past = c.Past[len(c.Past)-MaxPast:]
			}
		}
		return d, true
	}

	return 0, false
}

// Restart starts a new connection for a live call, if gen is the current one.
func (c *Call) Restart(gen int) bool {
	if c.State != Live || gen != c.Gen {
		return false
	}
	c.Gen++
	c.signals = 0

	return true
}

// Signal reports whether a phone may pass on a signal for connection gen.
func (c *Call) Signal(gen int, size int) bool {
	if c.State != Live || gen != c.Gen || size == 0 || size > MaxSignal || c.signals >= MaxSignals {
		return false
	}
	c.signals++

	return true
}

func (c *Call) pickUp(now time.Time) {
	c.State, c.At = Live, now
	c.Gen++
	c.signals = 0
}
