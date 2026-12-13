// Package realtime holds every phone's WebSocket inside this process: no
// Reverb, no Redis. It knows nothing about HTTP routing or Laravel; the
// socket handler authenticates a phone and calls Serve.
package realtime

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"app/domain/chat"
)

// Hub knows which phone is connected and which room each device is in.
// Matching runs in the matchmaker's goroutine and each chat in its room's.
type Hub struct {
	mu      sync.Mutex
	all     map[*conn]struct{}
	devices map[string]*conn // the live connection of each device
	rooms   map[string]*room // the room each device is in
	last    map[string]after // each device's ended chat, until it looks again
	safety  Safety
	match   *matchmaker
	hold    time.Duration
	closing atomic.Bool
	done    sync.WaitGroup
}

func NewHub(safety Safety) *Hub {
	h := &Hub{
		all:     map[*conn]struct{}{},
		devices: map[string]*conn{},
		rooms:   map[string]*room{},
		last:    map[string]after{},
		safety:  safety,
		hold:    chat.HoldFor,
	}
	h.match = newMatchmaker(h.startRoom, safety.Blocked)

	return h
}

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
	c.send(Message{Type: TypeHello, Device: fingerprint(device)})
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
	defer h.mu.Unlock()

	if old := h.devices[c.device]; old != nil {
		old.close(Message{Type: TypeReplaced}, closeReplaced)
	}
	h.done.Add(1)
	h.all[c] = struct{}{}
	h.devices[c.device] = c

	return h.rooms[c.device]
}

func (h *Hub) remove(c *conn) {
	h.mu.Lock()
	if _, ok := h.all[c]; !ok {
		h.mu.Unlock()
		return
	}
	delete(h.all, c)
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
}

func (h *Hub) roomOf(device string) *room {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.rooms[device]
}

// startRoom seats a and b together, unless one of them is gone or already
// in a room. It reports which of the two can still be matched.
func (h *Hub) startRoom(a, b *conn) (okA, okB bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	okA = h.devices[a.device] == a && h.rooms[a.device] == nil
	okB = h.devices[b.device] == b && h.rooms[b.device] == nil
	if !okA || !okB {
		return okA, okB
	}

	rm := newRoom(h, a, b)
	h.rooms[a.device], h.rooms[b.device] = rm, rm
	go rm.loop()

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
func (h *Hub) lookAgain(c *conn) {
	if h.roomOf(c.device) != nil || h.banned(c) {
		return
	}
	h.mu.Lock()
	delete(h.last, c.device)
	h.mu.Unlock()
	h.match.join(c)
}

// Handoff runs while the process stops: it refuses new connections, tells
// every phone to reconnect (to the new copy), and waits for them to close.
// Rooms are not carried over yet: saving them to SQLite will happen here.
func (h *Hub) Handoff(ctx context.Context) error {
	h.closing.Store(true)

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
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
