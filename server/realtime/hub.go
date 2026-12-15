// Package realtime holds every phone's WebSocket inside this process: no
// Reverb, no Redis. It knows nothing about HTTP routing or Laravel; the
// socket handler authenticates a phone and calls Serve.
package realtime

import (
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"app/domain/chat"
	"app/domain/game"
	"app/domain/mood"
	"app/domain/stats"
)

// Hub knows which phone is connected and which room each device is in.
// Matching runs in the matchmaker's goroutine and each chat in its room's.
type Hub struct {
	mu      sync.Mutex
	all     map[*conn]struct{}
	devices map[string]*conn              // the live connection of each device
	rooms   map[string]*room              // the room each device is in
	live    map[int]*room                 // active game/call rooms for saved contacts
	last    map[string]after              // each device's ended chat, until it looks again
	owners  map[string]map[*conn]struct{} // each contacts owner's live connections
	safety  Safety
	saved   Saved
	people  Contacts
	photos  Photos // optional photo store for symmetric Lv 1–4 unblur
	count   Counter
	relay   Relay      // the TURN relay for video calls; nil without one
	restore sync.Mutex // one saved room is picked up at a time
	match   *matchmaker
	hold    time.Duration
	closing atomic.Bool
	done    sync.WaitGroup
}

func NewHub(safety Safety, saved Saved, count Counter, people Contacts) *Hub {
	h := &Hub{
		all:     map[*conn]struct{}{},
		devices: map[string]*conn{},
		rooms:   map[string]*room{},
		live:    map[int]*room{},
		last:    map[string]after{},
		owners:  map[string]map[*conn]struct{}{},
		safety:  safety,
		saved:   saved,
		people:  people,
		count:   count,
		hold:    chat.HoldFor,
	}
	h.match = newMatchmaker(h.startRoom, safety.Blocked)

	return h
}

// UseRelay gives video calls the built-in TURN relay.
func (h *Hub) UseRelay(r Relay) { h.relay = r }

// Online counts the devices connected right now.
func (h *Hub) Online() int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return len(h.devices)
}

// Serve upgrades the request and blocks until the connection ends.
func (h *Hub) Serve(w http.ResponseWriter, r *http.Request, device, country string) {
	if h.closing.Load() {
		http.Error(w, "restarting", http.StatusServiceUnavailable)
		return
	}

	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}

	c := newConn(ws, device, country)
	who, signed := h.people.Who(device)
	c.who = who
	c.send(Message{Type: TypeHello, Device: fingerprint(device), Signed: signed, Photo: h.hasPhoto(who)})
	h.pickUp(device)
	if rm := h.add(c); rm != nil {
		rm.attach(c)
	}
	defer h.remove(c)

	c.run(r.Context(), h.receive)
}

// add makes c its device's live connection and returns the device's room.
// An older tab of the same device is told it was replaced.
func (h *Hub) add(c *conn) *room {
	h.mu.Lock()
	if old := h.devices[c.device]; old != nil {
		old.close(Message{Type: TypeReplaced}, closeReplaced)
	}
	h.done.Add(1)
	h.all[c] = struct{}{}
	h.devices[c.device] = c
	became := h.own(c)
	rm := h.rooms[c.device]
	h.mu.Unlock()

	if became {
		h.notifyPresence(c.who, true)
	}

	return rm
}

func (h *Hub) remove(c *conn) {
	h.mu.Lock()
	if _, ok := h.all[c]; !ok {
		h.mu.Unlock()
		return
	}
	delete(h.all, c)
	gone := h.disown(c)
	if h.devices[c.device] == c {
		delete(h.devices, c.device)
		delete(h.last, c.device)
	}
	rm := h.rooms[c.device]
	h.mu.Unlock()
	h.done.Done()

	h.match.leave(c)
	if rm != nil {
		rm.detach(c)
	}
	if gone {
		h.notifyPresence(c.who, false)
		h.dropOwnerLive(c.who)
	}
}

func (h *Hub) roomOf(device string) *room {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.rooms[device]
}

// startRoom seats a and b together, unless one of them is gone or already
// in a room. It reports which of the two can still be matched.
func (h *Hub) startRoom(a, b *conn, moods [2]mood.Mood, lang game.Lang) (okA, okB bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	okA = h.devices[a.device] == a && h.rooms[a.device] == nil
	okB = h.devices[b.device] == b && h.rooms[b.device] == nil
	if !okA || !okB {
		return okA, okB
	}

	rm := newRoom(h, a, b, moods, lang)
	h.rooms[a.device], h.rooms[b.device] = rm, rm
	go rm.loop()
	h.count.Add(stats.ChatsStarted, 1)

	return true, true
}

// endRoom forgets rm, so both devices can look for someone new. Each can
// still block or report the other until then. It runs in rm's goroutine.
func (h *Hub) endRoom(rm *room) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for i, s := range rm.seats {
		if h.rooms[s.device] == rm {
			delete(h.rooms, s.device)
		}
		h.last[s.device] = rm.after(chat.Seat(i))
	}
}

// lookAgain sends c to the matchmaker, unless it is banned.
func (h *Hub) lookAgain(c *conn, md mood.Mood, lang game.Lang) {
	if h.roomOf(c.device) != nil || h.banned(c) {
		return
	}
	h.mu.Lock()
	delete(h.last, c.device)
	h.mu.Unlock()
	h.match.join(c, md, lang)
}
