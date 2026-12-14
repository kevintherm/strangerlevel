package realtime

import (
	"testing"
	"time"

	"app/domain/chat"
	"app/domain/game"
	"app/domain/level"
)

func TestXPContinuesPastLevelFourEveryFiftyTurns(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)

	// Bring the room to 149 turns (just before the first 50-turn mark past Lv 4).
	rm := h.roomOf("device-a")
	done := make(chan struct{})
	rm.do(func() {
		t0 := time.Now().Add(-2 * time.Hour)
		for i := range 149 {
			rm.turns.RecordLength(chat.Seat(i%2), 5, t0.Add(time.Duration(i)*5*time.Second))
		}
		close(done)
	})
	<-done

	// Seat 1 sends the 150th turn (since turn 149 was seat 0).
	b.send(Message{Type: TypeSay, ID: "m150", Text: "sudah seratus lima puluh"})
	b.expect(TypeMsg)
	a.expect(TypeMsg)

	for _, p := range []*phone{a, b} {
		xp := p.expect(TypeXP)
		if xp.Level != int(level.Max) || xp.Turns != 150 || xp.Start != 150 || xp.Next != 200 || xp.Milestone != level.MilestoneMark {
			t.Errorf("xp at 150 = %+v, want lv=4 turns=150 start=150 next=200 milestone=mark", xp)
		}
	}
}

func TestNgobrolAnswerReactAndReply(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	reach(t, h, "device-a", level.Friends)
	a.send(Message{Type: TypeKey, Key: sampleKey(1)})
	b.expect(TypeKey)
	b.send(Message{Type: TypeKey, Key: sampleKey(2)})
	a.expect(TypeKey)

	a.send(Message{Type: TypeGame, Act: "invite", Game: string(game.Same)})
	a.expect(TypeGame)
	b.expect(TypeGame)
	b.send(Message{Type: TypeGame, Act: "yes"})
	a.expect(TypeGame)
	b.expect(TypeGame)

	c1, iv1 := sampleBox(10)
	c2, iv2 := sampleBox(12)
	a.send(Message{Type: TypeGame, Act: "answer", Cipher: c1, IV: iv1})
	a.expect(TypeGame)
	b.expect(TypeGame)
	b.send(Message{Type: TypeGame, Act: "answer", Cipher: c2, IV: iv2})
	ga := a.expect(TypeGame).Play.Talk
	gb := b.expect(TypeGame).Play.Talk
	if ga.TheirRef >= 0 || ga.TheirRef != gb.MineRef {
		t.Fatalf("expected matching negative answer ref, got a=%+v b=%+v", ga, gb)
	}

	// React to partner's revealed answer (encrypted, negative seq).
	rc, riv := sampleBox(4)
	a.send(Message{Type: TypeReact, Seq: ga.TheirRef, Cipher: rc, IV: riv})
	if m := a.expect(TypeReacted); m.Seq != ga.TheirRef || m.From != "me" || m.Cipher != rc {
		t.Fatalf("a react = %+v", m)
	}
	if m := b.expect(TypeReacted); m.Seq != gb.MineRef || m.From != "them" || m.Cipher != rc {
		t.Fatalf("b react = %+v", m)
	}

	// Reply quoting partner's revealed answer via negative Re.
	a.send(Message{Type: TypeSay, ID: "rep1", Text: "lucu banget", Re: ga.TheirRef})
	if m := a.expect(TypeMsg); m.Re != ga.TheirRef {
		t.Fatalf("reply msg a = %+v", m)
	}
	a.expect(TypeXP)
	if m := b.expect(TypeMsg); m.Re != gb.MineRef {
		t.Fatalf("reply msg b = %+v", m)
	}
	b.expect(TypeXP)
}

func TestWordChainReactToPartnerWord(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	reach(t, h, "device-a", level.Friends)
	a.send(Message{Type: TypeKey, Key: sampleKey(3)})
	b.expect(TypeKey)
	b.send(Message{Type: TypeKey, Key: sampleKey(4)})
	a.expect(TypeKey)

	a.send(Message{Type: TypeGame, Act: "invite", Game: string(game.Chain)})
	a.expect(TypeGame)
	b.expect(TypeGame)
	b.send(Message{Type: TypeGame, Act: "yes"})
	a.expect(TypeGame)
	b.expect(TypeGame)

	// Skip versus countdown directly into Playing.
	rm := h.roomOf("device-a")
	done := make(chan struct{})
	rm.do(func() {
		rm.play.match.Tick(time.Now().Add(time.Minute))
		rm.gameChanged(time.Now())
		close(done)
	})
	<-done
	ga := a.expect(TypeGame).Play
	b.expect(TypeGame)

	// Seat 0 plays a valid word starting with ga.Letter.
	word := map[string]string{"a": "anak", "b": "buku", "d": "dadu", "k": "kopi", "m": "makan", "p": "pintu", "s": "susu", "t": "tamu"}[ga.Letter]
	a.send(Message{Type: TypeGame, Act: "word", Text: word})
	a.expect(TypeGame)
	b.expect(TypeGame)

	// Seat 1 reacts to seat 0's word (index 0). Seat 0 reacting to their own word is refused.
	rc, riv := sampleBox(4)
	a.send(Message{Type: TypeGame, Act: "react", Opt: 0, Cipher: rc, IV: riv})
	a.expect(TypeError)

	b.send(Message{Type: TypeGame, Act: "react", Opt: 0, Cipher: rc, IV: riv})
	va := a.expect(TypeGame).Play
	vb := b.expect(TypeGame).Play
	if len(va.Words[0].Reacts) != 1 || va.Words[0].Reacts[0].From != "them" || va.Words[0].Reacts[0].Cipher != rc {
		t.Fatalf("a chain reacts = %+v", va.Words[0].Reacts)
	}
	if len(vb.Words[0].Reacts) != 1 || vb.Words[0].Reacts[0].From != "me" {
		t.Fatalf("b chain reacts = %+v", vb.Words[0].Reacts)
	}
}

func TestRateItPlaysFiveRoundsAndOpensRatingsTogether(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	reach(t, h, "device-a", level.Friends)

	a.send(Message{Type: TypeGame, Act: "invite", Game: string(game.Rate)})
	a.expect(TypeGame)
	b.expect(TypeGame)
	b.send(Message{Type: TypeGame, Act: "yes"})
	if v := a.expect(TypeGame).Play; v.Kind != "rate" || v.Phase != "talk" || v.Talk.Round != 1 || v.Talk.Rounds != game.RateRounds {
		t.Fatalf("start rate = %+v", v)
	}
	b.expect(TypeGame)

	// Out-of-range rating is refused.
	a.send(Message{Type: TypeGame, Act: "rate", Opt: 11})
	a.expect(TypeError)

	for r := range game.RateRounds {
		a.send(Message{Type: TypeGame, Act: "rate", Opt: 8})
		a.expect(TypeGame)
		if vb := b.expect(TypeGame).Play.Talk; vb.Answered.Them != 1 || vb.Choice != -1 {
			t.Fatalf("round %d waiting b = %+v", r+1, vb)
		}
		b.send(Message{Type: TypeGame, Act: "rate", Opt: 9})
		va := a.expect(TypeGame).Play
		vb := b.expect(TypeGame).Play
		if len(va.Talk.Rated) != r+1 || va.Talk.Rated[r].Mine != 8 || va.Talk.Rated[r].Theirs != 9 || va.Talk.Rated[r].Ref >= 0 {
			t.Fatalf("round %d rated a = %+v", r+1, va.Talk.Rated)
		}
		if vb.Talk.Rated[r].Mine != 9 || vb.Talk.Rated[r].Theirs != 8 {
			t.Fatalf("round %d rated b = %+v", r+1, vb.Talk.Rated)
		}
		if r == game.RateRounds-1 && (va.Phase != "over" || vb.Phase != "over") {
			t.Fatalf("expected over after round 5, got %s / %s", va.Phase, vb.Phase)
		}
	}
}
