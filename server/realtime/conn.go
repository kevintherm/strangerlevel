package realtime

import (
	"context"
	"encoding/json"
	"time"

	"github.com/coder/websocket"
)

const (
	// Cloudflare drops WebSockets that stay silent for 100 seconds.
	pingEvery = 25 * time.Second
	sendQueue = 64
	maxRead   = 16 << 10
)

// conn is one phone. Its reader runs in Serve's goroutine and its writer in
// its own, so a slow phone never blocks anyone else: when its queue is full
// it gets disconnected and reconnects.
type conn struct {
	ws     *websocket.Conn
	device string
	out    chan Message
	last   chan Message
}

func newConn(ws *websocket.Conn, device string) *conn {
	ws.SetReadLimit(maxRead)

	return &conn{
		ws:     ws,
		device: device,
		out:    make(chan Message, sendQueue),
		last:   make(chan Message, 1),
	}
}

func (c *conn) send(m Message) {
	select {
	case c.out <- m:
	default:
		c.ws.Close(websocket.StatusPolicyViolation, "too slow")
	}
}

// close sends m as the final message, then closes with "service restart".
func (c *conn) close(m Message) {
	select {
	case c.last <- m:
	default:
	}
}

func (c *conn) run(ctx context.Context, receive func(*conn, Message)) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go c.write(ctx, cancel)

	for {
		_, data, err := c.ws.Read(ctx)
		if err != nil {
			return
		}

		var m Message
		if json.Unmarshal(data, &m) != nil {
			c.ws.Close(websocket.StatusUnsupportedData, "bad message")
			return
		}
		receive(c, m)
	}
}

func (c *conn) write(ctx context.Context, cancel context.CancelFunc) {
	defer cancel()

	ping := time.NewTicker(pingEvery)
	defer ping.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case m := <-c.out:
			if c.writeJSON(ctx, m) != nil {
				return
			}
		case m := <-c.last:
			c.writeJSON(ctx, m)
			c.ws.Close(websocket.StatusServiceRestart, "restarting")
			return
		case <-ping.C:
			if c.ws.Ping(ctx) != nil {
				return
			}
		}
	}
}

func (c *conn) writeJSON(ctx context.Context, m Message) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	return c.ws.Write(ctx, websocket.MessageText, data)
}
