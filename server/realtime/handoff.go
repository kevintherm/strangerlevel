package realtime

import (
	"context"
	"time"

	"github.com/coder/websocket"

	"app/domain/call"
	"app/domain/chat"
	"app/domain/contact"
	"app/domain/game"
	"app/domain/mood"
	"app/domain/stats"
)

// restoreGrace is how long a restored room keeps quiet about someone who
// hasn't reconnected yet: after a deploy both phones come back within
// moments, and neither should see the other flash "away".
const restoreGrace = 10 * time.Second

// Saved keeps rooms while the server restarts: the stopping copy saves
// them, the new one takes each back when one of its two people reconnects.
type Saved interface {
	Save(rooms []SavedRoom) error
	// Take returns the saved room device was in, and forgets it.
	Take(device string) (SavedRoom, bool)
}

// SavedRoom is one chat, written down.
type SavedRoom struct {
	ID    string
	Lang  game.Lang
	Began time.Time
	Seats [2]SavedSeat
	Turns chat.SavedTurns
	Log   chat.SavedLog
	// Saving each other as contacts, and the contact once they did.
	Offer   contact.SavedOffer
	Contact int
	Keep    Keeping     // the chat going into the contact's history
	Games   game.Record // a match in progress isn't kept, only the score
	// The video call: the phones stay connected to each other meanwhile.
	Call call.Call
}

type SavedSeat struct {
	Device  string
	Country string
	Key     string
	Until   time.Time // when the seat is given up, if its person doesn't return
	Wide    bool      // met outside their mood
	Mood    mood.Mood
}

// Handoff runs while the process stops: it refuses new connections, saves
// every room, tells every phone to reconnect (to the new copy), and waits
// for them to close.
func (h *Hub) Handoff(ctx context.Context) error {
	h.closing.Store(true)

	h.mu.Lock()
	rooms := map[*room]struct{}{}
	for _, rm := range h.rooms {
		rooms[rm] = struct{}{}
	}
	h.mu.Unlock()

	var saved []SavedRoom
	for rm := range rooms {
		if s, ok := rm.stop(time.Now().Add(h.hold)); ok {
			saved = append(saved, s)
		}
	}
	err := h.saved.Save(saved)
	h.count.Add(stats.RoomsSaved, len(saved))

	h.mu.Lock()
	for c := range h.all {
		c.close(Message{Type: TypeReconnect}, websocket.StatusServiceRestart)
	}
	h.mu.Unlock()

	finished := make(chan struct{})
	go func() {
		h.done.Wait()
		close(finished)
	}()

	select {
	case <-finished:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// stop writes the room down and ends its goroutine without telling anyone:
// the chat goes on in the new copy. Anything sent after this is resent by
// the phone once it reconnects.
func (r *room) stop(until time.Time) (SavedRoom, bool) {
	out := make(chan SavedRoom, 1)
	r.do(func() {
		s := SavedRoom{ID: r.id, Lang: r.lang, Began: r.began, Turns: r.turns.Save(), Log: r.log.Save(), Offer: r.offer.Save(), Contact: r.contact, Keep: r.keep, Games: r.play.record, Call: r.call}
		for i, seat := range r.seats {
			s.Seats[i] = SavedSeat{Device: seat.device, Country: seat.country, Key: seat.key, Until: seat.until, Wide: seat.wide, Mood: seat.mood}
			if seat.conn != nil {
				s.Seats[i].Until = until
			}
		}
		r.over = true
		out <- s
	})

	select {
	case s := <-out:
		return s, true
	case <-r.done:
		select {
		case s := <-out:
			return s, true
		default:
			return SavedRoom{}, false
		}
	}
}

// pickUp brings back the room device was in before the restart, if any.
func (h *Hub) pickUp(device string) {
	h.restore.Lock()
	defer h.restore.Unlock()

	if h.roomOf(device) != nil {
		return
	}
	s, ok := h.saved.Take(device)
	if !ok {
		return
	}

	rm := restoredRoom(h, s, time.Now().Add(restoreGrace))
	h.mu.Lock()
	for _, seat := range rm.seats {
		if h.rooms[seat.device] != nil {
			h.mu.Unlock()
			return // one of them already moved on to someone new
		}
	}
	for _, seat := range rm.seats {
		h.rooms[seat.device] = rm
	}
	h.mu.Unlock()
	go rm.loop()
	h.count.Add(stats.RoomsRestored, 1)
}

func restoredRoom(h *Hub, s SavedRoom, quiet time.Time) *room {
	rm := &room{
		id:      s.ID,
		lang:    game.ParseLang(string(s.Lang)),
		began:   s.Began,
		hub:     h,
		turns:   chat.RestoreTurns(s.Turns),
		log:     chat.RestoreLog(s.Log),
		offer:   contact.RestoreOffer(s.Offer),
		contact: s.Contact,
		keep:    s.Keep,
		play:    play{record: s.Games},
		call:    s.Call,
		ops:     make(chan func(), 64),
		done:    make(chan struct{}),
	}
	for i, saved := range s.Seats {
		rm.seats[i] = &seat{device: saved.Device, country: saved.Country, key: saved.Key, until: saved.Until, quiet: quiet, wide: saved.Wide, mood: saved.Mood}
	}

	return rm
}
