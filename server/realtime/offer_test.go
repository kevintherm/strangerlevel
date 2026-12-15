package realtime

import (
	"context"
	"sync"
	"testing"

	"app/domain/chat"
)

// noContacts stands in for models.Contacts where contacts don't matter;
// models.Contacts has its own tests against SQLite (tests/feature).
type noContacts struct{ saved *savedPairs }

type savedPairs struct {
	mu    sync.Mutex
	pairs [][2]Saving
}

func (noContacts) Who(device string) (string, bool) { return "d:" + device, false }
func (noContacts) SignOut(string)                   {}
func (n noContacts) Save(a, b Saving, _ chat.SavedTurns) int {
	if n.saved != nil {
		n.saved.mu.Lock()
		defer n.saved.mu.Unlock()
		n.saved.pairs = append(n.saved.pairs, [2]Saving{a, b})
	}
	return 7
}
func (noContacts) List(string) []ContactInfo                         { return nil }
func (noContacts) History(string, int, int) ([]Note, bool, bool)     { return nil, false, false }
func (noContacts) Post(string, int, Note) (Posted, bool)             { return Posted{}, false }
func (noContacts) Carry(int, []Note, map[int]int)                    {}
func (noContacts) React(string, int, int, string) (string, bool)     { return "", false }
func (noContacts) Read(string, int, int)                             {}
func (noContacts) Rename(string, int, string) bool                   { return false }
func (noContacts) Forget(string, int, string, string) (string, bool) { return "", false }

func TestSavingEachOtherNeedsLevelTwoAndBothYes(t *testing.T) {
	h, base := testHub(t)
	saved := &savedPairs{}
	h.people = noContacts{saved: saved}
	a, b := pair(t, base)

	a.send(Message{Type: TypeSave})
	if m := a.expect(TypeError); m.Reason != ErrInvalid {
		t.Fatalf("an ask at Lv 1 got %+v", m)
	}

	levelUp(t, h, "device-a", "device-b")
	a.send(Message{Type: TypeSave})
	if m := a.expect(TypeOffer); m.Offer != "asked" {
		t.Fatalf("the asker got %+v", m)
	}
	if m := b.expect(TypeOffer); m.Offer != "request" {
		t.Fatalf("the other got %+v", m)
	}

	b.send(Message{Type: TypeSave})
	for _, p := range []*phone{a, b} {
		if m := p.expect(TypeOffer); m.Offer != "saved" || m.Contact != 7 {
			t.Fatalf("after both said yes: %+v", m)
		}
	}
	saved.mu.Lock()
	defer saved.mu.Unlock()
	if len(saved.pairs) != 1 || saved.pairs[0][0].Country != "ID" || saved.pairs[0][1].Country != "SG" {
		t.Fatalf("saved %+v", saved.pairs)
	}
}

func TestANoEndsAskingForTheChat(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	levelUp(t, h, "device-a", "device-b")

	a.send(Message{Type: TypeSave})
	a.expect(TypeOffer)
	b.expect(TypeOffer)
	b.send(Message{Type: TypeUnsave})
	for _, p := range []*phone{a, b} {
		if m := p.expect(TypeOffer); m.Offer != "closed" {
			t.Fatalf("after a no: %+v", m)
		}
	}

	a.send(Message{Type: TypeSave})
	if m := a.expect(TypeOffer); m.Offer != "closed" {
		t.Fatalf("asking again got %+v", m)
	}
}

func TestAnOfferStaysWhereItWasAskedAcrossARestart(t *testing.T) {
	saved := newMemorySaved()
	old := NewHub(newMemorySafety(), saved, newMemoryCounter(), noContacts{})
	a, b := pair(t, serve(t, old))
	levelUp(t, old, "device-a", "device-b")
	a.send(Message{Type: TypeSay, ID: "a1", Text: "simpan aku ya"})
	for _, p := range []*phone{a, b} {
		p.expect(TypeMsg)
		p.expect(TypeXP)
	}
	a.send(Message{Type: TypeSave})
	if m := a.expect(TypeOffer); m.After != 1 {
		t.Fatalf("the ask after message 1 got %+v", m)
	}
	b.expect(TypeOffer)

	fresh := NewHub(newMemorySafety(), saved, newMemoryCounter(), noContacts{})
	base := serve(t, fresh)
	go func() { _ = old.Handoff(context.Background()) }()
	for _, p := range []*phone{a, b} {
		p.expect(TypeReconnect)
	}
	for device, want := range map[string]string{"device-a": "asked", "device-b": "request"} {
		if m := dial(t, base, device, "ID").expect(TypeRoom); m.Offer != want || m.After != 1 {
			t.Errorf("%s came back to %+v", device, m)
		}
	}
}
