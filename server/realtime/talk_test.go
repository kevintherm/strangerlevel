package realtime

import "testing"

// startTalk has a ask for a Ngobrol game and b say yes; there's no versus.
func startTalk(t *testing.T, a, b *phone, kind string) (*GameView, *GameView) {
	t.Helper()
	a.send(Message{Type: TypeGame, Act: "invite", Game: kind})
	both(a, b)
	b.send(Message{Type: TypeGame, Act: "yes"})
	va, vb := both(a, b)
	if va.Phase != "talk" || va.Kind != kind || va.Talk == nil || vb.Talk == nil || va.Talk.Round != 1 {
		t.Fatalf("%s started: %+v", kind, va)
	}

	return va, vb
}

func TestSameQuestionKeepsAnswersSealedUntilBothAnswered(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	friends(t, h, "device-a")
	va, _ := startTalk(t, a, b, "same")
	if va.Talk.Question == nil || va.Talk.Rounds != 5 {
		t.Fatalf("round 1: %+v", va.Talk)
	}

	cipher, iv := sampleBox(40)
	a.send(Message{Type: TypeGame, Act: "answer", Cipher: cipher, IV: iv})
	va, vb := both(a, b)
	if va.Talk.Mine == nil || va.Talk.Theirs != nil || vb.Talk.Answered.Them != 1 || vb.Talk.Theirs != nil || vb.Talk.Mine != nil {
		t.Fatalf("one answer is not shown to the other yet: %+v / %+v", va.Talk, vb.Talk)
	}
	big, bigIV := sampleBox(400)
	b.send(Message{Type: TypeGame, Act: "answer", Cipher: big, IV: bigIV})
	if m := b.expect(TypeError); m.Reason != ErrInvalid {
		t.Fatalf("a long answer got %+v", m)
	}
	b.send(Message{Type: TypeGame, Act: "answer", Cipher: cipher, IV: iv})
	if _, vb = both(a, b); vb.Talk.Theirs == nil || vb.Talk.Theirs.Cipher != cipher {
		t.Fatalf("both answered: %+v", vb.Talk)
	}

	a.send(Message{Type: TypeGame, Act: "next"})
	if va, _ = both(a, b); va.Talk.Round != 1 || va.Talk.Next.Me != 1 {
		t.Fatalf("one next: %+v", va.Talk)
	}
	b.send(Message{Type: TypeGame, Act: "next"})
	if va, _ = both(a, b); va.Talk.Round != 2 || va.Talk.Mine != nil {
		t.Fatalf("both next: %+v", va.Talk)
	}
	b.send(Message{Type: TypeGame, Act: "stop"})
	if va, _ = both(a, b); va.Phase != "over" {
		t.Fatalf("stopped: %+v", va)
	}
}

func TestThisOrThatAndTwoTruths(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	friends(t, h, "device-a")
	va, _ := startTalk(t, a, b, "thisor")
	if len(va.Talk.Options) != 2 || va.Talk.Choice != -1 {
		t.Fatalf("round 1: %+v", va.Talk)
	}
	for range 5 {
		a.send(Message{Type: TypeGame, Act: "choose", Opt: 1})
		both(a, b)
		b.send(Message{Type: TypeGame, Act: "choose", Opt: 1})
		va, _ = both(a, b)
	}
	if va.Phase != "over" || va.Talk.Alike != 5 || len(va.Talk.Past) != 5 {
		t.Fatalf("after 5: %+v", va.Talk)
	}

	// b asks for Two Truths: b writes first, and a sees the lie only after guessing.
	b.send(Message{Type: TypeGame, Act: "invite", Game: "truths"})
	both(a, b)
	a.send(Message{Type: TypeGame, Act: "yes"})
	va, vb := both(a, b)
	if va.Talk.Write || !vb.Talk.Write {
		t.Fatalf("the asker writes: %+v / %+v", va.Talk, vb.Talk)
	}
	lines, iv := sampleBox(90)
	b.send(Message{Type: TypeGame, Act: "write", Cipher: lines, IV: iv, Opt: 2})
	if va, vb = both(a, b); va.Talk.Lines == nil || va.Talk.Lie != -1 || vb.Talk.Lie != 2 {
		t.Fatalf("written: %+v / %+v", va.Talk, vb.Talk)
	}
	a.send(Message{Type: TypeGame, Act: "lie", Opt: 0})
	if va, _ = both(a, b); va.Talk.Guess != 0 || va.Talk.Lie != 2 {
		t.Fatalf("guessed: %+v", va.Talk)
	}
	a.send(Message{Type: TypeGame, Act: "swap"})
	if va, _ = both(a, b); !va.Talk.Write || va.Talk.Round != 2 || va.Talk.Lines != nil {
		t.Fatalf("swapped: %+v", va.Talk)
	}

	// A Ngobrol game in play holds off other games, and comes back on reconnect.
	b.send(Message{Type: TypeGame, Act: "invite", Game: "doodle"})
	if m := b.expect(TypeError); m.Reason != ErrInvalid {
		t.Fatalf("an invite during Two Truths got %+v", m)
	}
	a.ws.CloseNow()
	b.expect(TypeAway)
	a2 := dial(t, base, "device-a", "ID")
	a2.expect(TypeRoom)
	if m := a2.expect(TypeGame); m.Play.Talk == nil || !m.Play.Talk.Write {
		t.Fatalf("after a reconnect: %+v", m.Play)
	}
}
