package chat_test

import (
	"strings"
	"testing"
	"time"

	"app/domain/chat"
)

func TestSavingDropsVoiceAudio(t *testing.T) {
	var l chat.Log
	at := time.Now()
	l.Add(0, "a", "hello there", at)
	l.AddVoice(1, "v", strings.Repeat("A", 100), "iv", 3000, at)

	back := chat.RestoreLog(l.Save())
	if back.Last() != 2 || len(back.First()) != 1 {
		t.Fatalf("restored log: last %d, first %d", back.Last(), len(back.First()))
	}
	if v := back.After(1)[0]; v.Cipher != "" || v.Ms != 3000 {
		t.Fatalf("voice note after restore: %+v", v)
	}
	if l.After(1)[0].Cipher == "" {
		t.Fatal("saving changed the live log")
	}

	var turns chat.Turns
	turns.Record(0, "hello there", at)
	if back := chat.RestoreTurns(turns.Save()); back.Count() != 1 || back.RecordLength(0, 5, at.Add(time.Minute)) {
		t.Fatal("restored turns lost who spoke last")
	}
}
