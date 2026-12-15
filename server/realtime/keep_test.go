package realtime

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"sync"
	"testing"
	"time"
)

// keptNotes records what Carry kept.
type keptNotes struct {
	noContacts
	mu    sync.Mutex
	notes []Note
}

func (k *keptNotes) Carry(_ int, notes []Note, seqs map[int]int) {
	k.mu.Lock()
	defer k.mu.Unlock()
	for _, n := range notes {
		seqs[n.Seq] = 100 + n.Seq
		k.notes = append(k.notes, n)
	}
}

func (k *keptNotes) kept() []Note {
	k.mu.Lock()
	defer k.mu.Unlock()
	return append([]Note(nil), k.notes...)
}

func seal(t *testing.T, key []byte, room, text string) (string, string) {
	t.Helper()
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	iv := make([]byte, gcm.NonceSize())
	_, _ = rand.Read(iv)
	enc := base64.StdEncoding.EncodeToString
	return enc(gcm.Seal(nil, iv, []byte(text), []byte(room))), enc(iv)
}

func TestASavedChatGoesIntoTheContactsHistory(t *testing.T) {
	h, base := testHub(t)
	kept := &keptNotes{}
	h.people = kept
	a, b := pair(t, base)
	levelUp(t, h, "device-a", "device-b")
	shareKeys(a, b)

	key := make([]byte, 32)
	_, _ = rand.Read(key)
	rm := h.roomOf("device-a")
	done := make(chan struct{})
	rm.do(func() {
		_, sa := rm.seatOf("device-a")
		now := time.Now()
		for i, text := range []string{"hi", "hey", "how", "are", "you", "fine"} {
			seat := sa
			if i%2 == 1 {
				seat = sa.Other()
			}
			rm.log.Add(seat, "p"+text, text, now)
		}
		c, iv := seal(t, key, rm.id, "secret seven")
		rm.log.AddCipher(sa.Other(), "c7", c, iv, now)
		close(done)
	})
	<-done

	a.send(Message{Type: TypeKeep, Key: base64.StdEncoding.EncodeToString(key)})
	if m := a.expect(TypeError); m.Reason != ErrInvalid {
		t.Fatalf("a key before saving got %+v", m)
	}
	a.send(Message{Type: TypeSave})
	a.expect(TypeOffer)
	b.expect(TypeOffer)
	b.send(Message{Type: TypeSave})
	a.expect(TypeOffer)
	b.expect(TypeOffer)

	wrong := make([]byte, 32)
	a.send(Message{Type: TypeKeep, Key: base64.StdEncoding.EncodeToString(wrong)})
	if m := a.expect(TypeError); m.Reason != ErrInvalid {
		t.Fatalf("a wrong key got %+v", m)
	}
	b.send(Message{Type: TypeKeep, Key: base64.StdEncoding.EncodeToString(key)})
	notes := waitKept(kept, 7)
	if len(notes) != 7 || notes[0].Text != "hi" || notes[6].Text != "secret seven" || notes[6].By != "d:device-b" || notes[0].By != "d:device-a" {
		t.Fatalf("kept %+v", notes)
	}

	// What they say after saving goes in too.
	c, iv := seal(t, key, rm.id, "still here")
	a.send(Message{Type: TypeSay, ID: "c8", Cipher: c, IV: iv, Len: 10})
	if notes = waitKept(kept, 8); len(notes) != 8 || notes[7].Text != "still here" {
		t.Fatalf("after saving, kept %+v", notes)
	}
}

func waitKept(k *keptNotes, n int) []Note {
	deadline := time.Now().Add(2 * time.Second)
	for len(k.kept()) < n && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	return k.kept()
}
