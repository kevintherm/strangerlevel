package realtime

import (
	"testing"

	"github.com/coder/websocket"

	"app/domain/chat"
)

func TestReactionsReachBothAndSurviveARejoin(t *testing.T) {
	_, base := testHub(t)
	a, b := pair(t, base)

	a.send(Message{Type: TypeSay, ID: "a1", Text: "halo dari jakarta"})
	a.expect(TypeMsg)
	a.expect(TypeXP)
	b.expect(TypeMsg)
	b.expect(TypeXP)
	// 35 bytes: as long as the longest emoji, a kiss with two skin tones.
	cipher, iv := sampleBox(35)

	// No keys yet: a reaction has nothing to be encrypted with.
	b.send(Message{Type: TypeReact, Seq: 1, Cipher: cipher, IV: iv})
	if m := b.expect(TypeError); m.Reason != ErrInvalid || m.Seq != 1 {
		t.Fatalf("a reaction before keys got %+v", m)
	}
	shareKeys(a, b)

	b.send(Message{Type: TypeReact, Seq: 1, Cipher: cipher, IV: iv})
	if m := b.expect(TypeReacted); m.Seq != 1 || m.From != "me" || m.Cipher != cipher {
		t.Errorf("b sees %+v", m)
	}
	if m := a.expect(TypeReacted); m.From != "them" || m.IV != iv {
		t.Errorf("a sees %+v", m)
	}

	// b drops and comes back: the reaction is still there, either way it resumes.
	b.ws.Close(websocket.StatusGoingAway, "tab closed")
	a.expect(TypeAway)
	b2 := dial(t, base, "device-b", "SG")
	b2.expect(TypeRoom)
	a.expect(TypeBack)
	b2.send(Message{Type: TypeResume, After: 1})
	if m := b2.expect(TypeReacted); m.Seq != 1 || m.From != "me" {
		t.Errorf("resume after 1 gave %+v", m)
	}
	b2.send(Message{Type: TypeResume, After: 0})
	if m := b2.expect(TypeMsg); len(m.Reacts) != 1 || m.Reacts[0].From != "me" || m.Reacts[0].Cipher != cipher {
		t.Errorf("resume after 0 gave %+v", m)
	}

	// Taking it back.
	b2.send(Message{Type: TypeReact, Seq: 1})
	if m := a.expect(TypeReacted); m.Seq != 1 || m.Cipher != "" {
		t.Errorf("taken back: %+v", m)
	}
}

func TestReactionsAreChecked(t *testing.T) {
	_, base := testHub(t)
	a, b := pair(t, base)
	shareKeys(a, b)
	a.send(Message{Type: TypeSay, ID: "a1", Text: "halo dari jakarta"})
	a.expect(TypeMsg)
	a.expect(TypeXP)

	big, bigIV := sampleBox(chat.MaxReactBytes + 1)
	small, iv := sampleBox(6)
	for name, m := range map[string]Message{
		"no such message":    {Type: TypeReact, Seq: 9, Cipher: small, IV: iv},
		"more than an emoji": {Type: TypeReact, Seq: 1, Cipher: big, IV: bigIV},
		"plain text":         {Type: TypeReact, Seq: 1, Text: "❤️"},
		"cipher with no iv":  {Type: TypeReact, Seq: 1, Cipher: small},
	} {
		a.send(m)
		if got := a.expect(TypeError); got.Reason != ErrInvalid {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}
