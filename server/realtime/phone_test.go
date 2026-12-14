package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// phone is a test WebSocket client, standing in for one device.
type phone struct {
	t  *testing.T
	ws *websocket.Conn
}

// testHub serves a hub where the device and country come from the query
// string, so each test client can be its own phone.
func testHub(t *testing.T) (*Hub, string) {
	t.Helper()
	h := NewHub(newMemorySafety(), newMemorySaved(), newMemoryCounter(), noContacts{})

	return h, serve(t, h)
}

// serve runs h on a test server and returns its WebSocket address.
func serve(t *testing.T, h *Hub) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		h.Serve(w, r, q.Get("device"), q.Get("country"))
	}))
	t.Cleanup(srv.Close)

	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

func dial(t *testing.T, base, device, country string) *phone {
	t.Helper()
	q := url.Values{"device": {device}, "country": {country}}
	ws, _, err := websocket.Dial(context.Background(), base+"/?"+q.Encode(), nil)
	if err != nil {
		t.Fatalf("dial %s: %v", device, err)
	}
	t.Cleanup(func() { ws.CloseNow() })

	p := &phone{t: t, ws: ws}
	p.expect(TypeHello)

	return p
}

func (p *phone) send(m Message) {
	p.t.Helper()
	data, _ := json.Marshal(m)
	if err := p.ws.Write(context.Background(), websocket.MessageText, data); err != nil {
		p.t.Fatalf("send %s: %v", m.Type, err)
	}
}

func (p *phone) next() (Message, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, data, err := p.ws.Read(ctx)
	if err != nil {
		return Message{}, err
	}
	var m Message
	err = json.Unmarshal(data, &m)

	return m, err
}

// expect reads the next message and fails unless it has type typ.
func (p *phone) expect(typ string) Message {
	p.t.Helper()
	m, err := p.next()
	if err != nil {
		p.t.Fatalf("waiting for %q: %v", typ, err)
	}
	if m.Type != typ {
		p.t.Fatalf("got %+v, want type %q", m, typ)
	}

	return m
}

// pair connects two phones and matches them.
func pair(t *testing.T, base string) (a, b *phone) {
	t.Helper()
	a, b = dial(t, base, "device-a", "ID"), dial(t, base, "device-b", "SG")
	a.send(Message{Type: TypeFind})
	a.expect(TypeWaiting)
	b.send(Message{Type: TypeFind})

	if m := a.expect(TypeRoom); m.Country != "SG" || m.Level != 1 || m.Next != 12 {
		t.Fatalf("a's room state: %+v", m)
	}
	if m := b.expect(TypeRoom); m.Country != "ID" {
		t.Fatalf("b's room state: %+v", m)
	}

	return a, b
}
