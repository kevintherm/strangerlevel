package realtime

import (
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/coder/websocket"

	"app/domain/chat"
	"app/domain/safety"
)

func sampleKey(seed byte) string {
	b := make([]byte, chat.KeyBytes)
	b[0] = 0x04
	b[1] = seed
	return base64.StdEncoding.EncodeToString(b)
}

func sampleBox(plainBytes int) (cipher, iv string) {
	c := make([]byte, chat.TagBytes+plainBytes)
	c[0] = 0xaa
	n := make([]byte, chat.IVBytes)
	n[0] = 0xbb
	return base64.StdEncoding.EncodeToString(c), base64.StdEncoding.EncodeToString(n)
}

func TestE2EKeyExchangeAndEncryptedRelay(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)

	keyA, keyB := sampleKey(1), sampleKey(2)
	a.send(Message{Type: TypeKey, Key: "bad"})
	if m := a.expect(TypeError); m.Reason != ErrInvalid {
		t.Fatalf("bad key got %+v", m)
	}

	a.send(Message{Type: TypeKey, Key: keyA})
	if m := b.expect(TypeKey); m.Key != keyA {
		t.Fatalf("b got key %+v, want %q", m, keyA)
	}
	b.send(Message{Type: TypeKey, Key: keyB})
	if m := a.expect(TypeKey); m.Key != keyB {
		t.Fatalf("a got key %+v, want %q", m, keyB)
	}

	// Changing a seat's key mid-room is rejected; resending the same key is fine.
	a.send(Message{Type: TypeKey, Key: sampleKey(9)})
	if m := a.expect(TypeError); m.Reason != ErrInvalid {
		t.Fatalf("key swap got %+v", m)
	}
	a.send(Message{Type: TypeKey, Key: keyA})

	// Encrypted messages before chat.Plain are refused.
	c0, iv0 := sampleBox(5)
	a.send(Message{Type: TypeSay, ID: "early", Cipher: c0, IV: iv0, Len: 5})
	if m := a.expect(TypeError); m.Reason != ErrInvalid || m.ID != "early" {
		t.Fatalf("early cipher got %+v", m)
	}

	// First chat.Plain messages are plaintext.
	for i := range chat.Plain {
		sender, other := a, b
		if i%2 == 1 {
			sender, other = b, a
		}
		sender.send(Message{Type: TypeSay, ID: fmt.Sprintf("p%d", i+1), Text: fmt.Sprintf("plain %d", i+1)})
		if m := sender.expect(TypeMsg); m.Seq != i+1 || m.Text == "" {
			t.Fatalf("plain %d sender got %+v", i+1, m)
		}
		if i == 0 {
			sender.expect(TypeXP)
		}
		other.expect(TypeMsg)
		if i == 0 {
			other.expect(TypeXP)
		}
	}

	// Past chat.Plain, plaintext is refused with ErrEncrypt so the client encrypts.
	a.send(Message{Type: TypeSay, ID: "m7", Text: "should encrypt"})
	if m := a.expect(TypeError); m.Reason != ErrEncrypt || m.ID != "m7" {
		t.Fatalf("plaintext past limit got %+v, want encrypt error", m)
	}

	// Encrypted message #7 is relayed as ciphertext with no plaintext.
	c7, iv7 := sampleBox(14)
	a.send(Message{Type: TypeSay, ID: "m7", Cipher: c7, IV: iv7, Len: 14})
	if m := a.expect(TypeMsg); m.Seq != chat.Plain+1 || m.Cipher != c7 || m.IV != iv7 || m.Text != "" {
		t.Fatalf("sender encrypted msg: %+v", m)
	}
	if m := b.expect(TypeMsg); m.Seq != chat.Plain+1 || m.Cipher != c7 || m.IV != iv7 || m.Text != "" || m.ID != "" {
		t.Fatalf("partner encrypted msg: %+v", m)
	}

	// Rejoining receives the room ID, partner's public key, and replays ciphertext.
	b.ws.Close(websocket.StatusGoingAway, "reload")
	a.expect(TypeAway)
	b2 := dial(t, base, "device-b", "SG")
	rm := b2.expect(TypeRoom)
	if rm.Room == "" || rm.Key != keyA || rm.Seq != chat.Plain+1 {
		t.Fatalf("rejoined room state = %+v", rm)
	}
	a.expect(TypeBack)

	b2.send(Message{Type: TypeResume, After: chat.Plain})
	if m := b2.expect(TypeMsg); m.Seq != chat.Plain+1 || m.Cipher != c7 || m.IV != iv7 {
		t.Fatalf("replayed encrypted msg: %+v", m)
	}

	// Reporting only keeps the first chat.Plain plaintext messages, never ciphertext.
	b2.send(Message{Type: TypeReport, Reason: safety.Spam})
	b2.expect(TypeEnded)
	a.expect(TypeEnded)

	reports := h.safety.(*memorySafety).reported()
	if len(reports) != 1 || len(reports[0].Messages) != chat.Plain {
		t.Fatalf("reports = %+v", reports)
	}
	for _, rm := range reports[0].Messages {
		if rm.Text == "" {
			t.Errorf("report included non-plaintext message: %+v", rm)
		}
	}
}
