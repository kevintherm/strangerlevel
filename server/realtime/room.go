package realtime

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"app/domain/chat"
)

// room is one chat between two people. Everything about it lives in its own
// goroutine, so it needs no locks: other goroutines hand it work through ops.
type room struct {
	id    string
	hub   *Hub
	seats [2]*seat
	turns chat.Turns
	log   chat.Log
	ops   chan func()
	done  chan struct{}
	timer *time.Timer
	over  bool
}

type seat struct {
	device  string
	country string
	key     string    // base64 ECDH P-256 public key, once shared
	conn    *conn     // nil while the person is away
	until   time.Time // while away: when the seat is given up
	limit   chat.Limiter
}

func newRoom(h *Hub, a, b *conn) *room {
	return &room{
		id:  newRoomID(),
		hub: h,
		seats: [2]*seat{
			{device: a.device, country: a.country, conn: a},
			{device: b.device, country: b.country, conn: b},
		},
		ops:  make(chan func(), 64),
		done: make(chan struct{}),
	}
}

func newRoomID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])

	return hex.EncodeToString(b[:])
}

func (r *room) loop() {
	for i := range r.seats {
		r.sendState(chat.Seat(i))
	}

	for !r.over {
		var expired <-chan time.Time
		if r.timer != nil {
			expired = r.timer.C
		}

		select {
		case op := <-r.ops:
			op()
		case <-expired:
			r.timer = nil
			r.expire(time.Now())
		}
	}
	if r.timer != nil {
		r.timer.Stop()
	}
	close(r.done)
}

// do runs op in the room's goroutine, unless the room has ended.
func (r *room) do(op func()) {
	select {
	case r.ops <- op:
	case <-r.done:
	}
}

func (r *room) attach(c *conn) {
	r.do(func() {
		s, i := r.seatOf(c.device)
		if s == nil || s.conn == c {
			return
		}
		wasAway := s.conn == nil
		s.conn, s.until = c, time.Time{}
		r.schedule()
		r.sendState(i)
		if wasAway {
			r.send(i.Other(), Message{Type: TypeBack})
		}
	})
}

// detach marks the person away and holds their seat. Their partner stays
// in the room: what must never be lost is the match itself.
func (r *room) detach(c *conn) {
	r.do(func() {
		s, i := r.seatOf(c.device)
		if s == nil || s.conn != c {
			return
		}
		s.conn, s.until = nil, time.Now().Add(r.hub.hold)
		r.schedule()
		r.send(i.Other(), Message{Type: TypeAway, Until: s.until.UnixMilli()})
	})
}

// expire ends the chat once someone stayed away longer than the hold.
func (r *room) expire(now time.Time) {
	for i, s := range r.seats {
		if s.conn == nil && !s.until.After(now) {
			r.end(chat.Seat(i).Other(), EndedGone)
			return
		}
	}
	r.schedule()
}

// schedule sets the timer for the earliest held seat.
func (r *room) schedule() {
	if r.timer != nil {
		r.timer.Stop()
		r.timer = nil
	}
	var first time.Time
	for _, s := range r.seats {
		if s.conn == nil && (first.IsZero() || s.until.Before(first)) {
			first = s.until
		}
	}
	if !first.IsZero() {
		r.timer = time.NewTimer(time.Until(first))
	}
}

// end closes the chat. The hub forgets the room before anyone hears about
// it, so a "find" sent right after "ended" is never refused.
func (r *room) end(to chat.Seat, reason string) {
	r.over = true
	r.hub.endRoom(r)
	r.send(to, Message{Type: TypeEnded, Reason: reason})
}

func (r *room) seatOf(device string) (*seat, chat.Seat) {
	for i, s := range r.seats {
		if s.device == device {
			return s, chat.Seat(i)
		}
	}

	return nil, 0
}

func (r *room) hasAnyKey() bool {
	return r.seats[0].key != "" || r.seats[1].key != ""
}

func (r *room) keysReady() bool {
	return r.seats[0].key != "" && r.seats[1].key != ""
}

func (r *room) send(to chat.Seat, m Message) {
	if c := r.seats[to].conn; c != nil {
		c.send(m)
	}
}
