package realtime

import (
	"testing"
	"time"

	"app/domain/chat"
)

// levelUp gives the room of device a the 12 turns that reach Lv 2,
// ending on b, so a's next message counts as a turn.
func levelUp(t *testing.T, h *Hub, a, b string) {
	t.Helper()
	rm := h.roomOf(a)
	done := make(chan struct{})
	rm.do(func() {
		_, sb := rm.seatOf(b)
		t0 := time.Now().Add(-time.Hour)
		for i := 0; i < 12; i++ {
			seat := sb
			if (11-i)%2 == 1 {
				seat = sb.Other()
			}
			rm.turns.RecordLength(seat, 5, t0.Add(time.Duration(i)*5*time.Second))
		}
		close(done)
	})
	<-done
}

func shareKeys(a, b *phone) {
	a.send(Message{Type: TypeKey, Key: sampleKey(1)})
	b.expect(TypeKey)
	b.send(Message{Type: TypeKey, Key: sampleKey(2)})
	a.expect(TypeKey)
}

func TestVoiceNotesUnlockAtLevelTwo(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	shareKeys(a, b)
	cipher, iv := sampleBox(20 << 10)

	a.send(Message{Type: TypeVoice, ID: "early", Cipher: cipher, IV: iv, Ms: 4000})
	if m := a.expect(TypeError); m.Reason != ErrInvalid || m.ID != "early" {
		t.Fatalf("a voice note at Lv 1 got %+v", m)
	}

	levelUp(t, h, "device-a", "device-b")
	a.send(Message{Type: TypeVoice, ID: "v1", Cipher: cipher, IV: iv, Ms: 4000})
	if m := a.expect(TypeMsg); m.From != "me" || m.ID != "v1" || m.Ms != 4000 || m.Cipher != cipher {
		t.Fatalf("a's own voice note came back as %+v", m)
	}
	if m := b.expect(TypeMsg); m.From != "them" || m.ID != "" || m.Ms != 4000 || m.Cipher != cipher || m.IV != iv {
		t.Fatalf("b got %+v", m)
	}
	// It counts as a turn, like a message.
	if m := a.expect(TypeXP); m.Turns != 13 || m.Level != 2 {
		t.Fatalf("a's xp after the voice note: %+v", m)
	}
	b.expect(TypeXP)

	// A resend after reconnecting is confirmed again, never doubled.
	a.send(Message{Type: TypeVoice, ID: "v1", Cipher: cipher, IV: iv, Ms: 4000})
	if m := a.expect(TypeMsg); m.ID != "v1" {
		t.Fatalf("resend got %+v", m)
	}
	b.send(Message{Type: TypePing})
	b.expect(TypePong)
}

func TestVoiceNotesAreChecked(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	shareKeys(a, b)
	levelUp(t, h, "device-a", "device-b")

	cipher, iv := sampleBox(1000)
	big, bigIV := sampleBox(chat.MaxVoiceBytes)
	for name, m := range map[string]Message{
		"too short": {ID: "s", Cipher: cipher, IV: iv, Ms: 500},
		"too long":  {ID: "l", Cipher: cipher, IV: iv, Ms: 70_000},
		"too big":   {ID: "b", Cipher: big, IV: bigIV, Ms: 4000},
		"no id":     {Cipher: cipher, IV: iv, Ms: 4000},
		"text":      {ID: "t", Text: "hi", Cipher: cipher, IV: iv, Ms: 4000},
		"no audio":  {ID: "n", IV: iv, Ms: 4000},
	} {
		m.Type = TypeVoice
		a.send(m)
		if got := a.expect(TypeError); got.Reason != ErrInvalid {
			t.Errorf("%s: got %+v", name, got)
		}
	}
	b.send(Message{Type: TypePing})
	b.expect(TypePong) // b heard none of them
}
