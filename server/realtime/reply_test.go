package realtime

import "testing"

func TestRepliesCarryTheMessageTheyQuote(t *testing.T) {
	_, base := testHub(t)
	a, b := pair(t, base)

	a.send(Message{Type: TypeSay, ID: "a1", Text: "halo dari jakarta"})
	a.expect(TypeMsg)
	a.expect(TypeXP)
	b.expect(TypeMsg)
	b.expect(TypeXP)

	b.send(Message{Type: TypeSay, ID: "b1", Text: "halo juga, dari bekasi", Re: 1})
	if m := a.expect(TypeMsg); m.Re != 1 || m.Seq != 2 {
		t.Fatalf("the reply reached the partner as %+v", m)
	}
	if m := b.expect(TypeMsg); m.Re != 1 {
		t.Fatalf("the sender's copy lost the quote: %+v", m)
	}

	// Only an earlier message, never one still to come.
	b.send(Message{Type: TypeSay, ID: "b2", Text: "ini balesan ke masa depan", Re: 9})
	if m := b.expect(TypeError); m.Reason != ErrInvalid {
		t.Errorf("a reply to a message not sent yet got %+v", m)
	}
}
