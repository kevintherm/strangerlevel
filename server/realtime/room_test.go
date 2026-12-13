package realtime

import (
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestTwoStrangersChat(t *testing.T) {
	_, base := testHub(t)
	a, b := pair(t, base)

	a.send(Message{Type: TypeSay, ID: "a1", Text: "halo dari jakarta"})

	if m := a.expect(TypeMsg); m.From != "me" || m.ID != "a1" || m.Seq != 1 {
		t.Errorf("sender sees %+v", m)
	}
	if m := a.expect(TypeXP); m.Turns != 1 {
		t.Errorf("sender xp %+v", m)
	}
	if m := b.expect(TypeMsg); m.From != "them" || m.ID != "" || m.Text != "halo dari jakarta" {
		t.Errorf("partner sees %+v", m)
	}
	b.expect(TypeXP)

	// A resend after a reconnect must not show up twice.
	a.send(Message{Type: TypeSay, ID: "a1", Text: "halo dari jakarta"})
	if m := a.expect(TypeMsg); m.Seq != 1 {
		t.Errorf("resend got seq %d, want the original 1", m.Seq)
	}
}

func TestAccidentalExitKeepsTheMatch(t *testing.T) {
	_, base := testHub(t)
	a, b := pair(t, base)
	a.send(Message{Type: TypeSay, ID: "a1", Text: "jangan pergi"})
	a.expect(TypeMsg)
	b.expect(TypeMsg)
	b.expect(TypeXP)

	b.ws.Close(websocket.StatusGoingAway, "tab closed")
	a.expect(TypeXP)
	if m := a.expect(TypeAway); time.Until(time.UnixMilli(m.Until)) < 4*time.Minute {
		t.Errorf("seat held until %v, want about 5 minutes", time.UnixMilli(m.Until))
	}

	b2 := dial(t, base, "device-b", "SG")
	if m := b2.expect(TypeRoom); m.Seq != 1 || m.Turns != 1 {
		t.Errorf("rejoined state %+v", m)
	}
	a.expect(TypeBack)

	b2.send(Message{Type: TypeResume, After: 0})
	if m := b2.expect(TypeMsg); m.Text != "jangan pergi" || m.From != "them" {
		t.Errorf("replayed %+v", m)
	}
}

func TestSeatIsGivenUpAfterTheHold(t *testing.T) {
	h, base := testHub(t)
	h.hold = 100 * time.Millisecond
	a, b := pair(t, base)

	b.ws.Close(websocket.StatusGoingAway, "gone")
	a.expect(TypeAway)
	if m := a.expect(TypeEnded); m.Reason != EndedGone {
		t.Errorf("ended %+v", m)
	}

	a.send(Message{Type: TypeFind})
	a.expect(TypeWaiting)
}

func TestLeavingEndsTheChatForBoth(t *testing.T) {
	_, base := testHub(t)
	a, b := pair(t, base)

	a.send(Message{Type: TypeLeave})
	if m := a.expect(TypeEnded); m.Reason != EndedSelf {
		t.Errorf("a: %+v", m)
	}
	if m := b.expect(TypeEnded); m.Reason != EndedLeft {
		t.Errorf("b: %+v", m)
	}
}

func TestNobodyMatchesThemselves(t *testing.T) {
	_, base := testHub(t)
	first := dial(t, base, "device-a", "ID")
	first.send(Message{Type: TypeFind})
	first.expect(TypeWaiting)

	second := dial(t, base, "device-a", "ID")
	first.expect(TypeReplaced)
	if _, err := first.next(); websocket.CloseStatus(err) != closeReplaced {
		t.Errorf("old tab closed with %v, want %d", err, closeReplaced)
	}

	second.send(Message{Type: TypeFind})
	second.expect(TypeWaiting)
}

func TestFloodingIsSlowedDown(t *testing.T) {
	_, base := testHub(t)
	a, _ := pair(t, base)

	for i := range 6 {
		a.send(Message{Type: TypeSay, ID: string(rune('a' + i)), Text: "spam"})
	}
	var refused int
	for range 6 + 1 { // 5 messages, 1 xp (only the first counts), 1 error
		if m, _ := a.next(); m.Type == TypeError && m.Reason == ErrSlowDown {
			refused++
		}
	}
	if refused != 1 {
		t.Errorf("refused %d messages, want 1", refused)
	}
}

func TestChatNeedsARoom(t *testing.T) {
	_, base := testHub(t)
	p := dial(t, base, "device-a", "ID")

	p.send(Message{Type: TypeSay, ID: "x", Text: "halo"})
	if m := p.expect(TypeError); m.ID != "x" {
		t.Errorf("error %+v", m)
	}
	p.send(Message{Type: "teleport"})
	p.expect(TypeError)
}
