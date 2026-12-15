package realtime

import (
	"time"

	"app/domain/call"
	"app/domain/chat"
	"app/domain/contact"
	"app/domain/game"
	"app/domain/mood"
	"app/domain/stats"
)

// room is one chat between two people. Everything about it lives in its own
// goroutine, so it needs no locks: other goroutines hand it work through ops.
type room struct {
	id          string
	hub         *Hub
	lang        game.Lang // pool language: Indonesian ("id") or Global English ("en")
	seats       [2]*seat
	turns       chat.Turns
	log         chat.Log
	ops         chan func()
	done        chan struct{}
	timer       *time.Timer
	over        bool
	began       time.Time
	offer       contact.Offer // saving each other as contacts
	contact     int           // once they did
	contactOnly bool          // live games & calls for a saved contact (no stranger chat)
	contactSeq  int           // latest message seq in a contact-only room, for card anchors
	keep        Keeping       // once they did: the chat going into the contact's history
	play        play          // Lv 3 games
	call        call.Call     // the Lv 4 video call
	ring        *time.Timer   // while a call rings: when it's missed
}

type seat struct {
	device  string
	country string
	key     string    // base64 ECDH P-256 public key, once shared
	conn    *conn     // nil while the person is away
	until   time.Time // while away: when the seat is given up
	quiet   time.Time // after a restart: until then, the partner isn't told they're away
	limit   chat.Limiter
	wide    bool // no one in their mood came: they met anyone
	mood    mood.Mood
}

func newRoom(h *Hub, a, b *conn, moods [2]mood.Mood, lang game.Lang) *room {
	wide := [2]bool{mood.Widened(moods[0], moods[1]), mood.Widened(moods[1], moods[0])}

	return &room{
		id:   newRoomID(),
		hub:  h,
		lang: game.ParseLang(string(lang)),
		seats: [2]*seat{
			{device: a.device, country: a.country, conn: a, wide: wide[0], mood: moods[0]},
			{device: b.device, country: b.country, conn: b, wide: wide[1], mood: moods[1]},
		},
		ops:   make(chan func(), 64),
		done:  make(chan struct{}),
		began: time.Now(),
	}
}

func (r *room) loop() {
	r.schedule()
	r.scheduleRing(time.Now())
	for i := range r.seats {
		r.sendState(chat.Seat(i))
	}

	for !r.over {
		var expired, ticked, rang <-chan time.Time
		if r.timer != nil {
			expired = r.timer.C
		}
		if r.play.timer != nil {
			ticked = r.play.timer.C
		}
		if r.ring != nil {
			rang = r.ring.C
		}

		select {
		case op := <-r.ops:
			op()
		case <-expired:
			r.timer = nil
			r.expire(time.Now())
		case <-ticked:
			r.play.timer = nil
			r.tickGame(time.Now())
		case <-rang:
			r.ring = nil
			r.ringOut(time.Now())
		}
	}
	for _, t := range []*time.Timer{r.timer, r.play.timer, r.ring} {
		if t != nil {
			t.Stop()
		}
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
		wasAway, wasQuiet := s.conn == nil, !s.quiet.IsZero()
		s.conn, s.until, s.quiet = c, time.Time{}, time.Time{}
		r.schedule()
		r.sendState(i)
		if wasAway && !wasQuiet {
			r.hub.count.Add(stats.AwayBack, 1)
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
		r.hub.count.Add(stats.AwayHeld, 1)
		r.schedule()
		r.send(i.Other(), Message{Type: TypeAway, Until: s.until.UnixMilli()})
	})
}

// expire ends the chat once someone stayed away longer than the hold, and
// tells the partner about someone who didn't come back after a restart.
func (r *room) expire(now time.Time) {
	for i, s := range r.seats {
		if s.conn == nil && !s.until.After(now) {
			r.hub.count.Add(stats.AwayGone, 1)
			r.end(chat.Seat(i).Other(), EndedGone)
			return
		}
		if s.conn == nil && !s.quiet.IsZero() && !s.quiet.After(now) {
			s.quiet = time.Time{}
			r.send(chat.Seat(i).Other(), Message{Type: TypeAway, Until: s.until.UnixMilli()})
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
		if s.conn == nil && !s.quiet.IsZero() && s.quiet.Before(first) {
			first = s.quiet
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
	if r.hangUp(time.Now()) {
		r.callChanged(time.Now()) // the call's card stays in the ended chat
	}
	r.hub.endRoom(r)
	for name, n := range stats.Ended(int(r.turns.Level()), time.Since(r.began), reason == EndedLeft) {
		r.hub.count.Add(name, n)
	}
	r.send(to, Message{Type: TypeEnded, Reason: reason})
}
