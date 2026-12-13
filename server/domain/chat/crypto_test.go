package chat

import (
	"encoding/base64"
	"testing"
	"time"
)

func TestValidKeyAndCipher(t *testing.T) {
	rawKey := make([]byte, KeyBytes)
	rawKey[0] = 0x04
	goodKey := base64.StdEncoding.EncodeToString(rawKey)
	if !ValidKey(goodKey) {
		t.Error("expected uncompressed P-256 key to be valid")
	}

	rawKey[0] = 0x02
	if ValidKey(base64.StdEncoding.EncodeToString(rawKey)) {
		t.Error("compressed key prefix must be rejected")
	}
	if ValidKey("") || ValidKey("not-base64!") {
		t.Error("empty or bad base64 key must be rejected")
	}

	iv := base64.StdEncoding.EncodeToString(make([]byte, IVBytes))
	cipher := base64.StdEncoding.EncodeToString(make([]byte, TagBytes+5))
	n, ok := ValidCipher(cipher, iv)
	if !ok || n != 5 {
		t.Errorf("ValidCipher = (%d, %v), want (5, true)", n, ok)
	}

	emptyCipher := base64.StdEncoding.EncodeToString(make([]byte, TagBytes))
	if _, ok := ValidCipher(emptyCipher, iv); ok {
		t.Error("0-byte plaintext ciphertext must be rejected")
	}
	if _, ok := ValidCipher(cipher, base64.StdEncoding.EncodeToString(make([]byte, 8))); ok {
		t.Error("short IV must be rejected")
	}
}

func TestEffectiveLengthAndEncryptedLog(t *testing.T) {
	if got := EffectiveLength(10, 4); got != 4 {
		t.Errorf("EffectiveLength(10, 4) = %d, want 4", got)
	}
	if got := EffectiveLength(3, 12); got != 3 {
		t.Errorf("EffectiveLength(3, 12) = %d, want 3", got)
	}
	if got := EffectiveLength(0, 12); got != 0 {
		t.Errorf("EffectiveLength(0, 12) = %d, want 0", got)
	}

	var l Log
	now := time.Now()
	for i := range Plain {
		l.Add(Seat(i%2), "", "plain", now)
	}
	e, added := l.AddCipher(0, "c1", "Y2lwaGVy", "aXY=", now)
	if !added || e.Seq != Plain+1 || e.Text != "" || e.Cipher != "Y2lwaGVy" {
		t.Fatalf("AddCipher = %+v, added=%v", e, added)
	}
	if dup, added := l.AddCipher(0, "c1", "Y2lwaGVy", "aXY=", now); added || dup.Seq != e.Seq {
		t.Errorf("duplicate AddCipher = %+v, added=%v", dup, added)
	}
	if len(l.First()) != Plain {
		t.Errorf("First() len = %d, want %d", len(l.First()), Plain)
	}
	for _, entry := range l.First() {
		if entry.Cipher != "" {
			t.Errorf("encrypted entry leaked into First(): %+v", entry)
		}
	}
}
