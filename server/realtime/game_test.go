package realtime

import (
	"testing"
	"time"

	"app/domain/chat"
	"app/domain/level"
)

// friends gives the room of a and b the turns of Lv 3, where games open.
func friends(t *testing.T, h *Hub, a string) {
	t.Helper()
	rm := h.roomOf(a)
	done := make(chan struct{})
	rm.do(func() {
		t0 := time.Now().Add(-time.Hour)
		for i := 0; i < level.Thresholds[level.Friends]; i++ {
			rm.turns.RecordLength(chat.Seat(i%2), 5, t0.Add(time.Duration(i)*5*time.Second))
		}
		close(done)
	})
	<-done
}

// skip runs the room's game clock to the end of the current phase.
func skip(h *Hub, a string) {
	rm := h.roomOf(a)
	done := make(chan struct{})
	rm.do(func() {
		if m := rm.play.match; m != nil && !m.Until.IsZero() {
			rm.tickGame(m.Until)
		}
		close(done)
	})
	<-done
}

// both reads the next game state of each phone.
func both(a, b *phone) (*GameView, *GameView) {
	return a.expect(TypeGame).Play, b.expect(TypeGame).Play
}

// startGame has a ask for kind, b say yes, and both get past the versus.
func startGame(t *testing.T, h *Hub, a, b *phone, kind string) (*GameView, *GameView) {
	t.Helper()
	a.send(Message{Type: TypeGame, Act: "invite", Game: kind})
	if va, vb := both(a, b); va.Phase != "asked" || va.By != "me" || vb.By != "them" || vb.Kind != kind {
		t.Fatalf("the ask: %+v / %+v", va, vb)
	}
	b.send(Message{Type: TypeGame, Act: "yes"})
	if va, _ := both(a, b); va.Phase != "versus" {
		t.Fatalf("after yes: %+v", va)
	}
	skip(h, "device-a")

	return both(a, b)
}

func TestGamesOpenAtLevelThree(t *testing.T) {
	h, base := testHub(t)
	a, _ := pair(t, base)
	levelUp(t, h, "device-a", "device-b")

	a.send(Message{Type: TypeGame, Act: "invite", Game: "chain"})
	if m := a.expect(TypeError); m.Reason != ErrInvalid {
		t.Fatalf("an invite at Lv 2 got %+v", m)
	}
}

func TestDoodleDuelShowsTheWordOnlyToTheDrawer(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	friends(t, h, "device-a")

	va, vb := startGame(t, h, a, b, "doodle")
	if !va.Draw || va.Word == nil || vb.Draw || vb.Word != nil || vb.Hint == nil || va.Round != 1 {
		t.Fatalf("round 1: %+v / %+v", va, vb)
	}

	a.send(Message{Type: TypeInk, Ink: &Ink{S: 1, C: 2, P: []int{10, 10, 500, 500}}})
	if m := b.expect(TypeInk); m.Ink == nil || len(m.Ink.P) != 4 || m.Ink.C != 2 {
		t.Fatalf("the guesser got %+v", m)
	}
	b.send(Message{Type: TypeInk, Ink: &Ink{S: 1, P: []int{1, 1}}}) // not theirs to draw: dropped

	b.send(Message{Type: TypeGame, Act: "guess", Text: "zzzz"})
	if m := b.expect(TypeGame); m.Reason != GuessMissed { // the guesser's phone posts it in the chat
		t.Fatalf("a missed guess: %+v", m)
	}
	if _, vb := both(a, b); len(vb.Guesses) != 1 || vb.Guesses[0].Text != "zzzz" {
		t.Fatalf("after a wrong guess: %+v", vb)
	}
	b.send(Message{Type: TypeGame, Act: "guess", Text: va.Word.EN})
	if m := b.expect(TypeGame); m.Reason != GuessHit {
		t.Fatalf("the right guess: %+v", m)
	}
	va, vb = both(a, b)
	if vb.Phase != "pause" || !vb.Solved || vb.Word == nil || vb.Points.Me <= va.Points.Me || va.Points.Me == 0 {
		t.Fatalf("after the right guess: %+v / %+v", va, vb)
	}

	skip(h, "device-a")
	if va, vb := both(a, b); va.Draw || !vb.Draw || va.Round != 2 {
		t.Fatalf("round 2 should be b's to draw: %+v / %+v", va, vb)
	}
}

func TestWordChainPassesTheTurnAndRefusesBadWords(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	friends(t, h, "device-a")

	va, _ := startGame(t, h, a, b, "chain")
	if !va.Turn || va.Lives.Me != 3 || va.Letter == "" {
		t.Fatalf("a's first turn: %+v", va)
	}

	a.send(Message{Type: TypeGame, Act: "word", Text: "qqq"})
	if m := a.expect(TypeGame); m.Reason != "letter" || !m.Play.Turn {
		t.Fatalf("a wrong letter got %+v", m)
	}
	first := map[string]string{"a": "anak", "b": "buku", "d": "dapur", "k": "kucing", "m": "makan", "p": "pintu", "s": "sapi", "t": "topi"}
	a.send(Message{Type: TypeGame, Act: "word", Text: first[va.Letter]})
	va, vb := both(a, b)
	if va.Turn || !vb.Turn || len(vb.Words) != 1 || vb.Words[0].Me || !va.Words[0].Me {
		t.Fatalf("after a's word: %+v / %+v", va, vb)
	}

	skip(h, "device-a") // b runs out of time
	if va, vb := both(a, b); vb.Lives.Me != 2 || va.Lives.Them != 2 || !va.Turn {
		t.Fatalf("after b's timeout: %+v / %+v", va, vb)
	}
}

func TestQuittingCountsAsALossAndRematchNeedsBoth(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	friends(t, h, "device-a")
	startGame(t, h, a, b, "chain")

	b.send(Message{Type: TypeGame, Act: "quit"})
	va, vb := both(a, b)
	if va.Result != "win" || vb.Result != "lose" || va.Wins.Me != 1 || vb.Wins.Them != 1 || va.Streak != 1 || va.Each["chain"].Me != 1 {
		t.Fatalf("after a quit: %+v / %+v", va, vb)
	}

	a.send(Message{Type: TypeGame, Act: "rematch"})
	if _, vb := both(a, b); vb.Rematch.Them != 1 || vb.Phase != "over" {
		t.Fatalf("one rematch: %+v", vb)
	}
	b.send(Message{Type: TypeGame, Act: "rematch"})
	if va, _ := both(a, b); va.Phase != "versus" || va.Wins.Me != 1 {
		t.Fatalf("the rematch: %+v", va)
	}
}

func TestAGameComesBackAfterAReconnect(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	friends(t, h, "device-a")
	startGame(t, h, a, b, "doodle")
	a.send(Message{Type: TypeInk, Ink: &Ink{S: 3, P: []int{1, 2, 3, 4}}})
	b.expect(TypeInk)

	b.ws.CloseNow()
	a.expect(TypeAway)
	b = dial(t, base, "device-b", "SG")
	b.expect(TypeRoom)
	if m := b.expect(TypeGame); m.Play.Phase != "play" || m.Play.Hint == nil {
		t.Fatalf("the game after a reconnect: %+v", m.Play)
	}
	if m := b.expect(TypeInk); len(m.Inks) != 1 || m.Inks[0].S != 3 {
		t.Fatalf("the drawing after a reconnect: %+v", m)
	}
}
