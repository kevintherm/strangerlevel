package realtime

import (
	"time"

	"app/domain/call"
	"app/domain/chat"
	"app/domain/game"
	"app/domain/level"
	"app/domain/stats"
)

// CallView is the Lv 4 video call as one person sees it.
type CallView struct {
	State string     `json:"state"`           // ringing, live, or empty for none
	Audio bool       `json:"audio,omitempty"` // true for audio-only live voice during games
	By    string     `json:"by,omitempty"`    // who asked: "me" or "them"; that phone makes the offer
	Ms    int        `json:"ms,omitempty"`    // live: how long it has been going
	Gen   int        `json:"gen,omitempty"`
	Past  []PastCall `json:"past,omitempty"`
	ICE   []ICE      `json:"ice,omitempty"` // where to reach the relay, while there is a call
}

// PastCall is a finished call, shown as a card under message After.
type PastCall struct {
	After int `json:"after"`
	Ms    int `json:"ms"`
}

// ICE is one server a phone may use to reach the other, in the shape of
// the browser's RTCIceServer.
type ICE struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

// Relay hands out short-lived logins to the built-in TURN relay. Without
// one, phones only try to reach each other directly.
type Relay interface {
	ICE(user string) []ICE
}

// callFrom runs a call act from seat from.
func (r *room) callFrom(from chat.Seat, m Message, now time.Time) {
	c := &r.call
	was := c.State
	var ok bool
	switch m.Act {
	case "ask":
		ok = r.turns.Level().Allows(level.Video) && c.Ask(from, now)
	case "voice":
		ok = r.turns.Level().Allows(level.Games) && r.play.match != nil && r.play.match.Phase != game.Over && c.AskAudio(from, now)
	case "yes", "no":
		ok = c.Answer(from, m.Act == "yes", now)
	case "cancel":
		ok = c.Cancel(from)
	case "end":
		ok = r.hangUp(now)
	case "restart":
		ok = c.Restart(m.Gen)
	}
	if !ok {
		r.send(from, Message{Type: TypeError, Reason: ErrInvalid})
		return
	}
	if was != call.Live && c.State == call.Live {
		r.hub.count.Add(stats.Calls, 1)
	}
	r.callChanged(now)
}

// signalFrom passes what one phone says to connect on to the other, unread.
func (r *room) signalFrom(from chat.Seat, m Message) {
	if r.call.Signal(m.Gen, len(m.Signal)) {
		r.send(from.Other(), Message{Type: TypeSignal, Gen: m.Gen, Signal: m.Signal})
	}
}

// hangUp ends the call, if there is one, and counts its length.
func (r *room) hangUp(now time.Time) bool {
	d, ok := r.call.End(r.lastSeq(), now)
	if ok && d > 0 {
		r.hub.count.Add(stats.CallSeconds, int(d.Seconds()))
	}

	return ok
}

// ringOut ends a call nobody picked up, or one that hit the 6-hour safety cap.
func (r *room) ringOut(now time.Time) {
	if r.call.Missed(now) || (r.call.OverLimit(now) && r.hangUp(now)) {
		r.callChanged(now)
		return
	}
	r.scheduleRing(now)
}

func (r *room) callChanged(now time.Time) {
	for i := range r.seats {
		r.sendCall(chat.Seat(i), now, false)
	}
	r.scheduleRing(now)
}

func (r *room) scheduleRing(now time.Time) {
	if r.ring != nil {
		r.ring.Stop()
		r.ring = nil
	}
	switch r.call.State {
	case call.Ringing:
		r.ring = time.NewTimer(max(0, r.call.At.Add(call.RingFor).Sub(now)))
	case call.Live:
		r.ring = time.NewTimer(max(0, r.call.At.Add(call.MaxDuration).Sub(now)))
	}
}

// sendCall sends seat to the call; on reconnect (again) only when there is
// one, or was.
func (r *room) sendCall(to chat.Seat, now time.Time, again bool) {
	c := &r.call
	if again && c.State == call.None && len(c.Past) == 0 {
		return
	}
	v := &CallView{State: string(c.State)}
	for _, p := range c.Past {
		v.Past = append(v.Past, PastCall{After: p.After, Ms: p.Ms})
	}
	if c.State != call.None {
		v.Audio, v.By, v.Gen = c.Audio, side(c.From, to), c.Gen
		if r.hub.relay != nil {
			v.ICE = r.hub.relay.ICE(r.id)
		}
	}
	if c.State == call.Live {
		v.Ms = int(now.Sub(c.At).Milliseconds())
	}
	r.send(to, Message{Type: TypeCall, Call: v})
}
