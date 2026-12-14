package contact

import (
	"strings"
	"testing"

	"app/domain/chat"
)

func TestBothMustAgree(t *testing.T) {
	var o Offer
	if !o.Ask(0, 7) || o.For(0) != Asked || o.For(1) != Request {
		t.Fatalf("after one ask: %q, %q", o.For(0), o.For(1))
	}
	if o.Ask(0, 7) {
		t.Fatal("asking twice changed something")
	}
	if !o.Ask(1, 7) || o.For(0) != Saved || o.For(1) != Saved {
		t.Fatalf("after both agreed: %q, %q", o.For(0), o.For(1))
	}
}

func TestOneAskPerChat(t *testing.T) {
	for _, who := range []chat.Seat{0, 1} {
		var o Offer
		o.Ask(0, 7)
		if !o.Drop(who) || o.For(0) != Closed || o.For(1) != Closed {
			t.Fatalf("drop by %d: %q, %q", who, o.For(0), o.For(1))
		}
		if o.Ask(0, 7) || o.Ask(1, 7) {
			t.Fatal("asked again after a no")
		}
	}
	var o Offer
	if o.Drop(0) {
		t.Fatal("dropped an ask nobody made")
	}
}

func TestCleanName(t *testing.T) {
	if n, ok := CleanName("  Anak   Bandung "); !ok || n != "Anak Bandung" {
		t.Fatalf("got %q %v", n, ok)
	}
	if _, ok := CleanName(strings.Repeat("a", MaxName+1)); ok {
		t.Fatal("too long a name was kept")
	}
	if _, ok := CleanName(""); !ok {
		t.Fatal("an empty name means the default one")
	}
}
