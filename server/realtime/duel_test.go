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
