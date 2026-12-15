package realtime

import (
	"crypto/rand"
	"encoding/hex"
	"slices"
	"time"

	"app/domain/chat"
	"app/domain/level"
)

// Chat is a running chat as the admin dashboard sees it: how far along it
// is, never what was said and never who. Devices are fingerprints.
type Chat struct {
	Ref     string    `json:"ref"` // a fingerprint of the room's ID
	Began   time.Time `json:"began"`
	Level   int       `json:"level"`
	Turns   int       `json:"turns"`
	Start   int       `json:"start"`
	Next    int       `json:"next"`
	Moods   []string  `json:"moods"`
	Devices []string  `json:"devices"`
	Mine    bool      `json:"mine"` // device, who asked, is in it
}

// MaxAdminTurns keeps a typo from sending a chat a million turns ahead.
const MaxAdminTurns = 10_000

func newRoomID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])

	return hex.EncodeToString(b[:])
}

// Chats lists the chats running now, device's own first, then the oldest.
func (h *Hub) Chats(device string) []Chat {
	out := []Chat{}
	for _, rm := range h.liveRooms() {
		got := make(chan Chat, 1)
		rm.do(func() { got <- rm.adminView(device) })
		select {
		case c := <-got:
			out = append(out, c)
		case <-rm.done:
		case <-time.After(time.Second):
		}
	}
	slices.SortFunc(out, func(a, b Chat) int {
		switch {
		case a.Mine && !b.Mine:
			return -1
		case b.Mine && !a.Mine:
			return 1
		}
		return a.Began.Compare(b.Began)
	})

	return out
}

// SetTurns moves the chat ref to n turns, as if its two people had talked
// them: both phones get the XP, and what the new level opens or closes.
func (h *Hub) SetTurns(ref string, n int) bool {
	if n < 0 || n > MaxAdminTurns {
		return false
	}
	for _, rm := range h.liveRooms() {
		if fingerprint(rm.id) == ref {
			rm.do(func() { rm.setTurns(n, time.Now()) })
			return true
		}
	}

	return false
}

func (h *Hub) liveRooms() []*room {
	h.mu.Lock()
	defer h.mu.Unlock()
	var rooms []*room
	for _, rm := range h.rooms {
		if !slices.Contains(rooms, rm) {
			rooms = append(rooms, rm)
		}
	}

	return rooms
}

func (r *room) adminView(device string) Chat {
	c := Chat{Ref: fingerprint(r.id), Began: r.began, Level: int(r.turns.Level()), Turns: r.turns.Count(), Start: r.turns.Start(), Next: r.turns.Next()}
	for _, s := range r.seats {
		c.Devices = append(c.Devices, fingerprint(s.device))
		c.Mine = c.Mine || s.device == device
		if md := string(s.mood); md != "" && !slices.Contains(c.Moods, md) {
			c.Moods = append(c.Moods, md)
		}
	}

	return c
}

// setTurns runs in the room's goroutine. Going down a level closes what it
// had opened: a game, a ringing or live call.
func (r *room) setTurns(n int, now time.Time) {
	before := r.turns.Count()
	if n == before {
		return
	}
	r.turns.Set(n)
	xp := r.xp()
	xp.Milestone = level.Milestone(before, n)
	for i := range r.seats {
		r.send(chat.Seat(i), xp)
	}
	lv, p := r.turns.Level(), &r.play
	if !lv.Allows(level.Games) && (p.asked || p.match != nil || p.talk != nil) {
		p.asked, p.match, p.talk = false, nil, nil
		r.gameChanged(now)
	}
	if (!lv.Allows(level.Games) || (!lv.Allows(level.Video) && !r.call.Audio)) && r.hangUp(now) {
		r.callChanged(now)
	}
}
