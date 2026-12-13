// Package realtime holds every phone's WebSocket inside this process: no
// Reverb, no Redis. It knows nothing about HTTP routing or Laravel; the
// socket handler authenticates a phone and calls Serve.
package realtime

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/coder/websocket"
)

// Hub tracks the open connections. Rooms and matching plug in here later.
type Hub struct {
	mu      sync.Mutex
	conns   map[*conn]struct{}
	closing atomic.Bool
	done    sync.WaitGroup
}

func NewHub() *Hub {
	return &Hub{conns: map[*conn]struct{}{}}
}

// Online counts the phones connected right now.
func (h *Hub) Online() int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return len(h.conns)
}

// Serve upgrades the request and blocks until the connection ends.
func (h *Hub) Serve(w http.ResponseWriter, r *http.Request, device string) {
	if h.closing.Load() {
		http.Error(w, "restarting", http.StatusServiceUnavailable)
		return
	}

	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}

	c := newConn(ws, device)
	h.add(c)
	defer h.remove(c)

	c.send(Message{Type: TypeHello, Device: fingerprint(device)})
	c.run(r.Context(), h.receive)
}

func (h *Hub) add(c *conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.done.Add(1)
	h.conns[c] = struct{}{}
}

func (h *Hub) remove(c *conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.conns[c]; ok {
		delete(h.conns, c)
		h.done.Done()
	}
}

// receive handles one message from a phone. Until rooms exist it only
// answers pings, which is all the spike needs.
func (h *Hub) receive(c *conn, m Message) {
	if m.Type == TypePing {
		c.send(Message{Type: TypePong})
	}
}

// Handoff runs while the process stops: it refuses new connections, tells
// every phone to reconnect (to the new copy), and waits for them to close.
// Saving rooms to SQLite will happen here, before the phones are told.
func (h *Hub) Handoff(ctx context.Context) error {
	h.closing.Store(true)

	h.mu.Lock()
	for c := range h.conns {
		c.close(Message{Type: TypeReconnect})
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
