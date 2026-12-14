package chat_test

import (
	"fmt"
	"testing"
	"time"

	"app/domain/chat"
	"app/domain/level"
)

var t0 = time.Date(2026, 12, 13, 20, 0, 0, 0, time.UTC)

func TestOnlyAnswersCountAsTurns(t *testing.T) {
	var turns chat.Turns
	at := t0
	say := func(from chat.Seat, text string, after time.Duration) bool {
		at = at.Add(after)
		return turns.Record(from, text, at)
	}

	steps := []struct {
		from  chat.Seat
		text  string
		after time.Duration
		want  bool
	}{
		{0, "halo", 0, true},
		{0, "ada orang?", 5 * time.Second, false}, // same side again
		{1, "k", 5 * time.Second, false},          // too short
		{1, "iya halo", time.Second, true},        // answers (gap since last count is 6 s)
		{0, "dari mana?", time.Second, false},     // under 3 s since the last counted turn
		{0, "kamu dari mana?", 3 * time.Second, true},
	}
	for i, s := range steps {
		if got := say(s.from, s.text, s.after); got != s.want {
			t.Errorf("step %d (%q): counted = %v, want %v", i, s.text, got, s.want)
		}
	}
	if turns.Count() != 3 {
		t.Errorf("count = %d, want 3", turns.Count())
	}
}

func TestTurnsReachLevels(t *testing.T) {
	var turns chat.Turns
	for i := range 12 {
		turns.Record(chat.Seat(i%2), "ngobrol", t0.Add(time.Duration(i)*chat.TurnGap))
	}
	if turns.Level() != level.Acquaintances || turns.Next() != 40 {
		t.Errorf("after 12 turns: level %d next %d", turns.Level(), turns.Next())
	}

	for i := 12; i < 150; i++ {
		turns.Record(chat.Seat(i%2), "ngobrol", t0.Add(time.Duration(i)*chat.TurnGap))
		if i == 127 && (turns.Level() != level.Close || turns.Start() != 100 || turns.Next() != 150) {
			t.Errorf("at 128 turns: level %d start %d next %d", turns.Level(), turns.Start(), turns.Next())
		}
	}
	if turns.Level() != level.Close || turns.Count() != 150 || turns.Start() != 150 || turns.Next() != 200 {
		t.Errorf("at 150 turns: level %d count %d start %d next %d", turns.Level(), turns.Count(), turns.Start(), turns.Next())
	}
}

func TestLimiterAllowsABurstThenOnePerSecond(t *testing.T) {
	var l chat.Limiter
	for i := range 5 {
		if !l.Allow(t0) {
			t.Fatalf("message %d of the burst was refused", i+1)
		}
	}
	if l.Allow(t0) {
		t.Error("the sixth message at once should be refused")
	}
	if !l.Allow(t0.Add(time.Second)) {
		t.Error("a second later one more should pass")
	}
}

func TestLogNumbersAndSkipsResends(t *testing.T) {
	var log chat.Log
	a, _ := log.Add(0, "a1", "halo", t0)
	b, _ := log.Add(1, "b1", "hai", t0)
	again, added := log.Add(0, "a1", "halo", t0)

	if a.Seq != 1 || b.Seq != 2 || added || again.Seq != 1 {
		t.Fatalf("seqs %d %d, resend added=%v seq %d", a.Seq, b.Seq, added, again.Seq)
	}
	if got := log.After(1); len(got) != 1 || got[0].Text != "hai" {
		t.Errorf("After(1) = %v", got)
	}
}

func TestLogKeepsTheRecentMessages(t *testing.T) {
	var log chat.Log
	for i := range 250 {
		log.Add(chat.Seat(i%2), fmt.Sprint(i), "x", t0)
	}
	if got := log.After(0); len(got) != 200 || got[0].Seq != 51 {
		t.Errorf("kept %d, first seq %d", len(got), got[0].Seq)
	}
}

func TestLogKeepsTheFirstMessagesForAReport(t *testing.T) {
	var log chat.Log
	for i := range 250 {
		log.Add(chat.Seat(i%2), "", "pesan", t0)
	}
	first := log.First()
	if len(first) != chat.Plain || first[0].Seq != 1 || first[chat.Plain-1].Seq != chat.Plain {
		t.Errorf("first = %+v", first)
	}
}

func TestValidText(t *testing.T) {
	long := make([]rune, chat.MaxLength+1)
	for i := range long {
		long[i] = 'a'
	}
	for text, want := range map[string]bool{"halo": true, "  ": false, "": false, string(long): false} {
		if chat.ValidText(text) != want {
			t.Errorf("ValidText(%.10q) != %v", text, want)
		}
	}
}
