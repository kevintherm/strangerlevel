package realtime

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// memorySaved stands in for models.Rooms.
type memorySaved struct {
	mu    sync.Mutex
	rooms []SavedRoom
}

func newMemorySaved() *memorySaved { return &memorySaved{} }

func (s *memorySaved) Save(rooms []SavedRoom) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rooms = append(s.rooms, rooms...)
	return nil
}

func (s *memorySaved) Take(device string) (SavedRoom, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, rm := range s.rooms {
		if rm.Seats[0].Device == device || rm.Seats[1].Device == device {
			s.rooms = append(s.rooms[:i], s.rooms[i+1:]...)
			return rm, true
		}
	}
	return SavedRoom{}, false
}

func TestAChatOutlivesARestart(t *testing.T) {
	saved := newMemorySaved()
	old := NewHub(newMemorySafety(), saved, newMemoryCounter(), noContacts{})
	a, b := pair(t, serve(t, old))
	a.send(Message{Type: TypeSay, ID: "a1", Text: "jangan pergi"})
	a.expect(TypeMsg)
	a.expect(TypeXP)
	b.expect(TypeMsg)
	b.expect(TypeXP)

	// The old copy stops; the new one is already running.
	fresh := NewHub(newMemorySafety(), saved, newMemoryCounter(), noContacts{})
	base := serve(t, fresh)
	go func() { _ = old.Handoff(context.Background()) }()
	for _, p := range []*phone{a, b} {
		p.expect(TypeReconnect)
		if _, err := p.next(); websocket.CloseStatus(err) != websocket.StatusServiceRestart {
			t.Fatalf("closed with %v, want 1012", err)
		}
	}

	a2 := dial(t, base, "device-a", "ID")
	m := a2.expect(TypeRoom)
	if m.Seq != 1 || m.Turns != 1 || m.Country != "SG" {
		t.Errorf("restored state %+v", m)
	}
	if m.Until != 0 {
		t.Error("a heard b was away during the restart")
	}
	b2 := dial(t, base, "device-b", "SG")
	if m2 := b2.expect(TypeRoom); m2.Room != m.Room {
		t.Errorf("b is in room %q, a in %q", m2.Room, m.Room)
	}

	b2.send(Message{Type: TypeResume, After: 0})
	if got := b2.expect(TypeMsg); got.Text != "jangan pergi" {
		t.Errorf("replayed %+v", got)
	}
	b2.send(Message{Type: TypeSay, ID: "b1", Text: "masih di sini"})
	b2.expect(TypeMsg)
	if got := a2.expect(TypeMsg); got.Text != "masih di sini" || got.Seq != 2 {
		t.Errorf("a got %+v after the restart", got)
	}
}

func TestSomeoneWhoDoesNotReturnIsAwayAfterTheGrace(t *testing.T) {
	saved := newMemorySaved()
	until := time.Now().Add(time.Minute)
	saved.rooms = []SavedRoom{{ID: "r1", Seats: [2]SavedSeat{
		{Device: "device-a", Country: "ID", Until: until},
		{Device: "device-b", Country: "SG", Until: until},
	}}}
	h := NewHub(newMemorySafety(), saved, newMemoryCounter(), noContacts{})
	a := dial(t, serve(t, h), "device-a", "ID")
	if m := a.expect(TypeRoom); m.Room != "r1" || m.Until != 0 {
		t.Fatalf("restored state %+v", m)
	}

	h.roomOf("device-a").do(func() {
		rm := h.roomOf("device-a")
		rm.expire(time.Now().Add(restoreGrace))
	})
	if m := a.expect(TypeAway); m.Until != until.UnixMilli() {
		t.Errorf("away until %v, want %v", m.Until, until.UnixMilli())
	}
}
