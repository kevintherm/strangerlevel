package feature_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"app/domain/chat"
	"app/models"
	"app/realtime"
	"app/tests"
)

// A contact's chat over two real sockets, kept in the real database.
func TestContactsChatOverTheSocketWhileBothAreOnline(t *testing.T) {
	ctx := tests.New(t).Context()
	people := models.NewContacts(ctx)
	h := realtime.NewHub(models.NewSafety(ctx), models.NewRooms(ctx), models.NewStats(ctx), people)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.Serve(w, r, r.URL.Query().Get("device"), "ID")
	}))
	t.Cleanup(srv.Close)
	id := people.Save(realtime.Saving{Device: "dev-a", Country: "ID"}, realtime.Saving{Device: "dev-b", Country: "SG"}, chat.SavedTurns{Count: 12, Last: 1, Started: true})

	a, b := connect(t, srv.URL, "dev-a"), connect(t, srv.URL, "dev-b")
	if p := a.expect(realtime.TypePresence); p.Contact != id || !p.Online {
		t.Fatalf("a's presence: %+v", p)
	}
	a.send(realtime.Message{Type: realtime.TypeContacts})
	if m := a.expect(realtime.TypeContacts); len(m.Contacts) != 1 || m.Contacts[0].ID != id || !m.Contacts[0].Online {
		t.Fatalf("a's contacts: %+v", m)
	}

	a.send(realtime.Message{Type: realtime.TypeSay, Contact: id, ID: "m1", Text: "halo lagi"})
	mine := a.expect(realtime.TypeMsg)
	theirs := b.expect(realtime.TypeMsg)
	if mine.From != "me" || mine.ID != "m1" || theirs.From != "them" || theirs.Text != "halo lagi" || theirs.Contact != id {
		t.Fatalf("a got %+v, b got %+v", mine, theirs)
	}
	if xp := b.expect(realtime.TypeXP); xp.Contact != id || xp.Turns != 13 {
		t.Fatalf("b's xp: %+v", xp)
	}
	a.expect(realtime.TypeXP)

	audio := base64.StdEncoding.EncodeToString([]byte("voice bundle"))
	b.send(realtime.Message{Type: realtime.TypeVoice, Contact: id, ID: "v1", Audio: audio, Ms: 3000, Re: mine.Seq})
	if m := a.expect(realtime.TypeMsg); m.Ms != 3000 || m.Re != mine.Seq || m.Audio != "" {
		t.Fatalf("a got the voice note as %+v", m)
	}
	b.expect(realtime.TypeMsg) // its own, confirmed; within the turn gap, so no xp

	b.send(realtime.Message{Type: realtime.TypeReact, Contact: id, Seq: mine.Seq, Text: "🔥"})
	if m := a.expect(realtime.TypeReacted); m.From != "them" || m.Text != "🔥" {
		t.Fatalf("a got the reaction as %+v", m)
	}
	b.expect(realtime.TypeReacted)

	a.send(realtime.Message{Type: realtime.TypeSay, Contact: id + 1, ID: "x", Text: "hai"})
	if m := a.expect(realtime.TypeError); m.Reason != realtime.ErrInvalid {
		t.Fatalf("writing to someone else's contact got %+v", m)
	}

	b.send(realtime.Message{Type: realtime.TypeForget, Contact: id})
	for _, p := range []*sock{a, b} {
		if m := p.expect(realtime.TypeForgot); m.Contact != id {
			t.Fatalf("got %+v", m)
		}
	}
}

type sock struct {
	t  *testing.T
	ws *websocket.Conn
}

func connect(t *testing.T, base, device string) *sock {
	t.Helper()
	ws, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(base, "http")+"/?"+url.Values{"device": {device}}.Encode(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ws.CloseNow() })
	s := &sock{t, ws}
	s.expect(realtime.TypeHello)

	return s
}

func (s *sock) send(m realtime.Message) {
	data, _ := json.Marshal(m)
	if err := s.ws.Write(context.Background(), websocket.MessageText, data); err != nil {
		s.t.Fatal(err)
	}
}

func (s *sock) expect(typ string) realtime.Message {
	s.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, data, err := s.ws.Read(ctx)
	var m realtime.Message
	if err == nil {
		err = json.Unmarshal(data, &m)
	}
	if err != nil || m.Type != typ {
		s.t.Fatalf("got %+v (%v), want %q", m, err, typ)
	}

	return m
}
