package realtime

import (
	"testing"

	"app/domain/game"
	"app/domain/level"
)

func advanceMatch(t *testing.T, h *Hub, device string) {
	t.Helper()
	rm := h.roomOf(device)
	done := make(chan struct{})
	rm.do(func() {
		rm.tickGame(rm.play.match.Until)
		close(done)
	})
	<-done
}

func TestQuizDuelScoresFasterAnswersAndFinishesAfterSevenRounds(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	reach(t, h, "device-a", level.Friends)

	a.send(Message{Type: TypeGame, Act: "invite", Game: string(game.Quiz)})
	a.expect(TypeGame)
	b.expect(TypeGame)
	b.send(Message{Type: TypeGame, Act: "yes"})
	a.expect(TypeGame)
	b.expect(TypeGame)

	advanceMatch(t, h, "device-a")
	for round := 1; round <= game.QuizRounds; round++ {
		va := a.expect(TypeGame).Play
		vb := b.expect(TypeGame).Play
		if va.Phase != "play" || va.Round != round || va.Quiz == nil || va.Quiz.Answer != -1 || len(va.Quiz.Options) != 4 {
			t.Fatalf("round %d play a = %+v", round, va)
		}
		if vb.Quiz.Q != va.Quiz.Q {
			t.Fatalf("both players must see the same question")
		}

		// Peek the right answer from the room so seat 0 always answers right and seat 1 picks wrong.
		var right int
		rm := h.roomOf("device-a")
		done := make(chan struct{})
		rm.do(func() {
			right = rm.play.match.Quiz().Answer
			close(done)
		})
		<-done

		a.send(Message{Type: TypeGame, Act: "pick", Opt: right})
		a.expect(TypeGame)
		if mid := b.expect(TypeGame).Play.Quiz; !mid.Them || mid.Answer != -1 {
			t.Fatalf("round %d mid b = %+v", round, mid)
		}

		b.send(Message{Type: TypeGame, Act: "pick", Opt: (right + 1) % 4})
		pa := a.expect(TypeGame).Play
		pb := b.expect(TypeGame).Play
		if pa.Phase != "pause" || pa.Quiz.Answer != right || pa.Points.Me <= 0 || pb.Points.Me != 0 {
			t.Fatalf("round %d pause a=%+v b=%+v", round, pa, pb)
		}
		advanceMatch(t, h, "device-a")
	}

	overA := a.expect(TypeGame).Play
	overB := b.expect(TypeGame).Play
	if overA.Phase != "over" || overA.Result != "win" || overB.Result != "lose" || overA.Wins.Me != 1 {
		t.Fatalf("over a=%+v b=%+v", overA, overB)
	}
}

func TestFourInARowDropAndWin(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	reach(t, h, "device-a", level.Friends)

	a.send(Message{Type: TypeGame, Act: "invite", Game: string(game.Four)})
	a.expect(TypeGame)
	b.expect(TypeGame)
	b.send(Message{Type: TypeGame, Act: "yes"})
	a.expect(TypeGame)
	b.expect(TypeGame)

	advanceMatch(t, h, "device-a")
	startA := a.expect(TypeGame).Play
	startB := b.expect(TypeGame).Play
	if startA.Phase != "play" || !startA.Turn || startB.Turn || startA.Four == nil || len(startA.Four.Board) != 42 {
		t.Fatalf("start a=%+v b=%+v", startA, startB)
	}

	// Seat 0 drops columns 0, 1, 2, 3 while seat 1 drops column 6 three times.
	// A second drop from seat 0 right after move 1 is out of turn and ignored.
	moves := [][2]int{{0, 0}, {1, 6}, {0, 1}, {1, 6}, {0, 2}, {1, 6}, {0, 3}}
	for i, mv := range moves {
		if mv[0] == 0 {
			a.send(Message{Type: TypeGame, Act: "drop", Opt: mv[1]})
			if i == 0 {
				a.send(Message{Type: TypeGame, Act: "drop", Opt: 5})
			}
		} else {
			b.send(Message{Type: TypeGame, Act: "drop", Opt: mv[1]})
		}
		va := a.expect(TypeGame).Play
		vb := b.expect(TypeGame).Play
		if i == 0 {
			if errMsg := a.expect(TypeError); errMsg.Reason != ErrInvalid {
				t.Fatalf("wrong turn = %+v, want invalid", errMsg)
			}
		}
		if i < len(moves)-1 {
			if va.Phase != "play" || va.Four.Moves != i+1 || va.Four.Last != mv[1] {
				t.Fatalf("move %d a=%+v", i+1, va)
			}
			continue
		}
		if va.Phase != "pause" || va.Result != "win" || vb.Result != "lose" || len(va.Four.Win) != 4 {
			t.Fatalf("pause a=%+v b=%+v", va, vb)
		}
		advanceMatch(t, h, "device-a")
		overA := a.expect(TypeGame).Play
		overB := b.expect(TypeGame).Play
		if overA.Phase != "over" || overA.Result != "win" || overB.Result != "lose" || overA.Wins.Me != 1 || overA.Each[string(game.Four)].Me != 1 {
			t.Fatalf("win a=%+v b=%+v", overA, overB)
		}
	}
}

func TestWordleDuelHidesOpponentLettersAndEndsOnFirstSolve(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	reach(t, h, "device-a", level.Friends)

	a.send(Message{Type: TypeGame, Act: "invite", Game: string(game.Wordle)})
	a.expect(TypeGame)
	b.expect(TypeGame)
	b.send(Message{Type: TypeGame, Act: "yes"})
	a.expect(TypeGame)
	b.expect(TypeGame)

	advanceMatch(t, h, "device-a")
	startA := a.expect(TypeGame).Play
	b.expect(TypeGame)
	if startA.Phase != "play" || startA.Wordle == nil || startA.Wordle.Answer != "" {
		t.Fatalf("start a=%+v", startA)
	}

	var secret string
	rm := h.roomOf("device-a")
	done := make(chan struct{})
	rm.do(func() {
		secret = rm.play.match.WordleSecret()
		close(done)
	})
	<-done

	// Wrong guess: opponent sees marks only, never the guessed word.
	wrong := "kamar"
	if wrong == secret {
		wrong = "bukan"
	}
	a.send(Message{Type: TypeGame, Act: "word", Text: wrong})
	va := a.expect(TypeGame).Play
	vb := b.expect(TypeGame).Play
	if len(va.Wordle.Mine) != 1 || va.Wordle.Mine[0].Word != wrong || len(vb.Wordle.Theirs) != 1 || len(vb.Wordle.Theirs[0]) != 5 || len(vb.Wordle.Mine) != 0 {
		t.Fatalf("after guess a=%+v b=%+v", va.Wordle, vb.Wordle)
	}

	// Unknown word is refused to sender only.
	b.send(Message{Type: TypeGame, Act: "word", Text: "zzzzz"})
	if refused := b.expect(TypeGame); refused.Reason != string(game.WordUnknown) {
		t.Fatalf("refused = %+v", refused)
	}

	// Seat 1 solves first -> pause reveals answer -> tick finishes match.
	b.send(Message{Type: TypeGame, Act: "word", Text: secret})
	pa := a.expect(TypeGame).Play
	pb := b.expect(TypeGame).Play
	if pb.Phase != "pause" || pb.Result != "win" || pa.Result != "lose" || pb.Wordle.Answer != secret {
		t.Fatalf("pause a=%+v b=%+v", pa, pb)
	}
	advanceMatch(t, h, "device-a")
	overA := a.expect(TypeGame).Play
	overB := b.expect(TypeGame).Play
	if overB.Phase != "over" || overB.Result != "win" || overA.Result != "lose" || overB.Wins.Me != 1 || overB.Each[string(game.Wordle)].Me != 1 {
		t.Fatalf("over a=%+v b=%+v", overA, overB)
	}
}
