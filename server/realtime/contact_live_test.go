package realtime

import (
	"testing"

	"app/domain/game"
	"app/domain/level"
)

type stubContacts struct {
	noContacts
	turns int
}

func (s *stubContacts) List(who string) []ContactInfo {
	other := map[string]string{"d:alice": "d:bob", "d:bob": "d:alice"}[who]
	if other == "" {
		return nil
	}
	return []ContactInfo{{ID: 42, Country: "ID", Level: int(level.For(s.turns)), Turns: s.turns, Other: other}}
}

func (s *stubContacts) History(who string, id, before int) ([]Note, bool, bool) {
	return nil, false, id == 42 && (who == "d:alice" || who == "d:bob")
}

func TestContactPresenceAndOfflineRefusal(t *testing.T) {
	h, base := testHub(t)
	h.people = &stubContacts{turns: level.Thresholds[level.Max]}

	a := dial(t, base, "alice", "ID")
	a.send(Message{Type: TypeContacts})
	list := a.expect(TypeContacts)
	if len(list.Contacts) != 1 || list.Contacts[0].Online {
		t.Fatalf("bob should be offline: %+v", list.Contacts)
	}

	a.send(Message{Type: TypeGame, Contact: 42, Act: "invite", Game: string(game.Wordle)})
	if err := a.expect(TypeError); err.Reason != ErrOffline || err.Contact != 42 {
		t.Fatalf("offline game invite got %+v", err)
	}
	a.send(Message{Type: TypeCall, Contact: 42, Act: "ask"})
	if err := a.expect(TypeError); err.Reason != ErrOffline || err.Contact != 42 {
		t.Fatalf("offline call ask got %+v", err)
	}

	b := dial(t, base, "bob", "ID")
	if p := a.expect(TypePresence); p.Contact != 42 || !p.Online {
		t.Fatalf("expected bob online presence, got %+v", p)
	}
	_ = b.ws.CloseNow()
	if p := a.expect(TypePresence); p.Contact != 42 || p.Online {
		t.Fatalf("expected bob offline presence, got %+v", p)
	}
}

func TestContactGameAndVideoCall(t *testing.T) {
	h, base := testHub(t)
	h.people = &stubContacts{turns: level.Thresholds[level.Max]}

	a := dial(t, base, "alice", "ID")
	b := dial(t, base, "bob", "ID")
	a.expect(TypePresence)

	// Start a Wordle Duel inside contact 42.
	a.send(Message{Type: TypeGame, Contact: 42, Act: "invite", Game: string(game.Wordle)})
	if g := a.expect(TypeGame); g.Contact != 42 || g.Play.Phase != "asked" || g.Play.By != "me" {
		t.Fatalf("alice invite got %+v", g)
	}
	if g := b.expect(TypeGame); g.Contact != 42 || g.Play.Phase != "asked" || g.Play.By != "them" {
		t.Fatalf("bob invite got %+v", g)
	}
	b.send(Message{Type: TypeGame, Contact: 42, Act: "yes"})
	for _, p := range []*phone{a, b} {
		if g := p.expect(TypeGame); g.Contact != 42 || g.Play.Phase != "versus" || g.Play.Kind != string(game.Wordle) {
			t.Fatalf("contact game start got %+v", g)
		}
	}

	// Start a Lv 4 video call inside contact 42.
	a.send(Message{Type: TypeCall, Contact: 42, Act: "ask"})
	if c := a.expect(TypeCall); c.Contact != 42 || c.Call.State != "ringing" || c.Call.By != "me" {
		t.Fatalf("alice call ask got %+v", c)
	}
	if c := b.expect(TypeCall); c.Contact != 42 || c.Call.State != "ringing" || c.Call.By != "them" {
		t.Fatalf("bob call ring got %+v", c)
	}
	b.send(Message{Type: TypeCall, Contact: 42, Act: "yes"})
	for _, p := range []*phone{a, b} {
		if c := p.expect(TypeCall); c.Contact != 42 || c.Call.State != "live" {
			t.Fatalf("contact call live got %+v", c)
		}
	}

	// Bob disconnecting ends the call cleanly for Alice.
	_ = b.ws.CloseNow()
	for {
		m, err := a.next()
		if err != nil {
			t.Fatalf("waiting for call end: %v", err)
		}
		if m.Type == TypeCall && m.Contact == 42 && m.Call.State == "" {
			break
		}
	}
}
