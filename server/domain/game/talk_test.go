package game

import "testing"

func seq(n int) func(int) int {
	i := 0
	return func(m int) int { i++; return (n + i) % m }
}

var sealed = Sealed{Cipher: "c", IV: "i"}

func TestSameQuestionRevealsTogetherAndGoesDeeper(t *testing.T) {
	g := StartTalk(Same, 0, 7, seq(0))
	if g.Round != 1 || g.After != 7 || g.Question() == (Line{}) {
		t.Fatalf("start: round %d after %d", g.Round, g.After)
	}
	if g.Next(0, 9) {
		t.Fatal("next before both answered")
	}
	if !g.Answer(0, sealed) || g.Answer(0, sealed) || g.Revealed() {
		t.Fatal("one answer, once, and not revealed yet")
	}
	if !g.Answer(1, sealed) || !g.Revealed() {
		t.Fatal("both answered: revealed")
	}
	if !g.Next(1, 9) || g.Round != 1 || !g.WantsNext(1) {
		t.Fatal("one next waits for the other")
	}
	if !g.Next(0, 12) || g.Round != 2 || g.After != 12 || g.Answered(0) {
		t.Fatalf("both next: round %d after %d", g.Round, g.After)
	}
	for g.Round < SameRounds {
		g.Answer(0, sealed)
		g.Answer(1, sealed)
		g.Next(0, 1)
		g.Next(1, 1)
	}
	g.Answer(0, sealed)
	g.Answer(1, sealed)
	g.Next(0, 1)
	if g.Next(1, 1); !g.Over {
		t.Fatal("after the last round the game ends")
	}
	if g.Answer(0, sealed) || g.Stop() {
		t.Fatal("nothing after it's over")
	}
}

func TestThisOrThatCountsTheSamePicks(t *testing.T) {
	g := StartTalk(ThisOr, 1, 3, seq(0))
	if g.Choose(0, 2) || !g.Choose(0, 0) || g.Choose(0, 1) {
		t.Fatal("a pick is 0 or 1, once a round")
	}
	first := g.Pair()
	g.Choose(1, 0)
	if g.Round != 2 || len(g.Rounds()) != 1 || !g.Rounds()[0].Alike || g.Rounds()[0].Pair != first || g.After != 3 {
		t.Fatalf("round 1 kept: %+v", g.Rounds())
	}
	for g.Round <= ThisOrRounds && !g.Over {
		g.Choose(0, 0)
		g.Choose(1, 1)
	}
	if !g.Over || g.Alike() != 1 || len(g.Rounds()) != ThisOrRounds {
		t.Fatalf("over %v, alike %d", g.Over, g.Alike())
	}
}

func TestTwoTruthsTakesTurns(t *testing.T) {
	g := StartTalk(Truths, 1, 0, seq(0))
	if g.Writer() != 1 || g.Write(0, sealed, 1) || g.Write(1, sealed, 3) {
		t.Fatal("only the asker writes first, and the lie is one of three")
	}
	if g.GuessLie(0, 1) {
		t.Fatal("no guess before the lines")
	}
	if !g.Write(1, sealed, 2) || g.Lie() != 2 || g.GuessLie(1, 0) {
		t.Fatal("the writer can't guess")
	}
	if g.Swap(0, 5) || !g.GuessLie(0, 2) || g.GuessLie(0, 1) || g.Guessed() != 2 {
		t.Fatal("one tap, can't change")
	}
	if g.Swap(1, 5) || !g.Swap(0, 5) || g.Writer() != 0 || g.Round != 2 || g.After != 5 || g.Guessed() != -1 || g.Lie() != -1 {
		t.Fatal("the guesser writes next")
	}
	if !g.Stop() || !g.Over {
		t.Fatal("stop ends it")
	}
}

func TestTalkKinds(t *testing.T) {
	for _, k := range []Kind{Same, ThisOr, Truths} {
		if !k.Valid() || !k.Talk() {
			t.Errorf("%s is a Ngobrol game", k)
		}
	}
	if Doodle.Talk() || Kind("dare").Valid() {
		t.Error("Doodle isn't Ngobrol; no truth or dare")
	}
	for i, tier := range sameQuestions {
		if len(tier) < 6 {
			t.Errorf("round %d has %d questions", i+1, len(tier))
		}
	}
}
