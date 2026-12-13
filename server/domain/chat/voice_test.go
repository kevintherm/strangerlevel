package chat_test

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"app/domain/chat"
)

func TestVoiceNotesAreChecked(t *testing.T) {
	iv := base64.StdEncoding.EncodeToString(make([]byte, chat.IVBytes))
	box := func(n int) string { return base64.StdEncoding.EncodeToString(make([]byte, n)) }

	if !chat.ValidVoice(box(5000), iv, 4000) {
		t.Error("a 4 s voice note was refused")
	}
	for name, ok := range map[string]bool{
		"under a second": chat.ValidVoice(box(5000), iv, 999),
		"over a minute":  chat.ValidVoice(box(5000), iv, 63_000),
		"too big":        chat.ValidVoice(box(chat.MaxVoiceBytes+1), iv, 4000),
		"only a tag":     chat.ValidVoice(box(chat.TagBytes), iv, 4000),
		"bad nonce":      chat.ValidVoice(box(5000), "AAAA", 4000),
	} {
		if ok {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestOldVoiceNotesLoseTheirAudioPastTheBudget(t *testing.T) {
	var l chat.Log
	audio := strings.Repeat("A", chat.VoiceBudget/3)
	for i := 0; i < 4; i++ {
		l.AddVoice(chat.Seat(i%2), fmt.Sprint(i), audio, "iv", 4000, t0)
	}

	all := l.After(0)
	if len(all) != 4 || all[3].Seq != 4 {
		t.Fatalf("log has %d entries, last %+v", len(all), all[len(all)-1].Seq)
	}
	if all[0].Cipher != "" || all[0].Ms != 4000 {
		t.Errorf("the oldest voice note kept its audio past the budget")
	}
	for _, e := range all[1:] {
		if e.Cipher == "" {
			t.Errorf("voice note %d lost its audio too soon", e.Seq)
		}
	}
}
