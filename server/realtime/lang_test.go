package realtime

import (
	"testing"
	"time"

	"app/domain/chat"
	"app/domain/game"
	"app/domain/level"
)

func TestIndonesianAndGlobalPoolsStayStrictlySeparated(t *testing.T) {
	h, base := testHub(t)
	h.match.patience = 20 * time.Millisecond

	idA := dial(t, base, "id-a", "ID")
	enA := dial(t, base, "en-a", "US")

	// Indonesian and Global users waiting at the same time must never match,
	// even after mood patience expires.
	idA.send(Message{Type: TypeFind, Lang: "id"})
	idA.expect(TypeWaiting)
	enA.send(Message{Type: TypeFind, Lang: "en"})
	enA.expect(TypeWaiting)

	time.Sleep(40 * time.Millisecond)

	// Another Global user matches enA (not idA), with Lang == "en".
	enB := dial(t, base, "en-b", "GB")
	enB.send(Message{Type: TypeFind, Lang: "en"})
	if r := enA.expect(TypeRoom); r.Lang != "en" || r.Country != "GB" {
		t.Fatalf("enA room = %+v", r)
	}
	if r := enB.expect(TypeRoom); r.Lang != "en" || r.Country != "US" {
		t.Fatalf("enB room = %+v", r)
	}

	// Another Indonesian user matches idA, with Lang == "id".
	idB := dial(t, base, "id-b", "ID")
	idB.send(Message{Type: TypeFind, Lang: "id"})
	if r := idA.expect(TypeRoom); r.Lang != "id" {
		t.Fatalf("idA room = %+v", r)
	}
	if r := idB.expect(TypeRoom); r.Lang != "id" {
		t.Fatalf("idB room = %+v", r)
	}
}

func TestGlobalRoomPlaysEnglishWordGames(t *testing.T) {
	h, base := testHub(t)
	a := dial(t, base, "en-1", "US")
	b := dial(t, base, "en-2", "GB")
	a.send(Message{Type: TypeFind, Lang: "en"})
	a.expect(TypeWaiting)
	b.send(Message{Type: TypeFind, Lang: "en"})
	a.expect(TypeRoom)
	b.expect(TypeRoom)

	// Jump to Lv 3 and start Wordle Duel in the Global room.
	rm := h.roomOf("en-1")
	done := make(chan struct{})
	rm.do(func() {
		rm.turns = chat.RestoreTurns(chat.SavedTurns{Count: level.Thresholds[level.Friends], Started: true})
		close(done)
	})
	<-done

	a.send(Message{Type: TypeGame, Act: "invite", Game: string(game.Wordle)})
	a.expect(TypeGame)
	b.expect(TypeGame)
	b.send(Message{Type: TypeGame, Act: "yes"})
	if g := a.expect(TypeGame); g.Play.Lang != "en" || g.Play.Kind != string(game.Wordle) {
		t.Fatalf("expected EN wordle versus, got %+v", g.Play)
	}
	b.expect(TypeGame)

	// Advance past count-in so guesses work.
	done = make(chan struct{})
	rm.do(func() {
		rm.tickGame(time.Now().Add(game.CountIn + time.Second))
		close(done)
	})
	<-done
	a.expect(TypeGame)
	b.expect(TypeGame)

	// Indonesian-only word is refused; English 5-letter word is accepted.
	a.send(Message{Type: TypeGame, Act: "word", Text: "makan"})
	if g := a.expect(TypeGame); g.Reason != string(game.WordUnknown) {
		t.Fatalf("Indonesian word in Global Wordle got %+v", g)
	}
	a.send(Message{Type: TypeGame, Act: "word", Text: "apple"})
	if g := a.expect(TypeGame); g.Reason != "" || len(g.Play.Wordle.Mine) != 1 {
		t.Fatalf("English word in Global Wordle got %+v", g)
	}
}
