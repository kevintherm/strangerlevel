package realtime

import (
	"testing"
	"time"
)

// moodHub is a test hub whose people run out of patience in a moment.
func moodHub(t *testing.T) string {
	t.Helper()
	h, base := testHub(t)
	h.match.patience = 300 * time.Millisecond

	return base
}

func find(p *phone, mood string) {
	p.send(Message{Type: TypeFind, Mood: mood})
}

func TestTheSameMoodMeetsFirst(t *testing.T) {
	base := moodHub(t)
	chill, deep, other := dial(t, base, "device-a", "ID"), dial(t, base, "device-b", "SG"), dial(t, base, "device-c", "MY")

	find(chill, "chill")
	chill.expect(TypeWaiting)
	find(deep, "deep")
	deep.expect(TypeWaiting) // a different mood doesn't meet right away
	find(other, "deep")

	if m := other.expect(TypeRoom); m.Country != "SG" {
		t.Errorf("deep met %q, not the other deep", m.Country)
	}
	deep.expect(TypeRoom)
}

func TestAnythingMeetsEveryMood(t *testing.T) {
	base := moodHub(t)
	vent, anything := dial(t, base, "device-a", "ID"), dial(t, base, "device-b", "SG")

	find(vent, "vent")
	vent.expect(TypeWaiting)
	find(anything, "")
	anything.expect(TypeRoom)
	vent.expect(TypeRoom)
}

func TestDifferentMoodsMeetOnceTheyHaveWaited(t *testing.T) {
	base := moodHub(t)
	flirt, chill := dial(t, base, "device-a", "ID"), dial(t, base, "device-b", "SG")

	find(flirt, "flirt")
	flirt.expect(TypeWaiting)
	find(chill, "chill")
	chill.expect(TypeWaiting)

	start := time.Now()
	flirt.expect(TypeRoom)
	chill.expect(TypeRoom)
	if waited := time.Since(start); waited < 150*time.Millisecond {
		t.Errorf("they met after %s, before anyone ran out of patience", waited)
	}
}

func TestAnUnknownMoodIsRefused(t *testing.T) {
	base := moodHub(t)
	p := dial(t, base, "device-a", "ID")

	find(p, "angry")
	if m := p.expect(TypeError); m.Reason != ErrInvalid {
		t.Errorf("got %+v", m)
	}
}

func TestAPhoneHearsWhenItsMoodWidens(t *testing.T) {
	base := moodHub(t)
	deep, chill, anything, vent := dial(t, base, "device-a", "ID"), dial(t, base, "device-b", "SG"),
		dial(t, base, "device-c", "MY"), dial(t, base, "device-d", "TH")

	find(deep, "deep")
	if m := deep.expect(TypeWaiting); m.Wide {
		t.Fatal("widened before its patience ran out")
	}
	if m := deep.expect(TypeWaiting); !m.Wide {
		t.Fatal("no word that the search widened")
	}

	// Both met outside their mood, and both chats say so, also after a rejoin.
	find(chill, "chill")
	if m := deep.expect(TypeRoom); !m.Wide {
		t.Error("deep's chat doesn't say it met outside its mood")
	}
	if m := chill.expect(TypeRoom); !m.Wide {
		t.Error("chill's chat doesn't say it met outside its mood")
	}

	// Anything never widens, and neither does a mood that Anything met.
	find(vent, "vent")
	vent.expect(TypeWaiting)
	find(anything, "")
	if m := anything.expect(TypeRoom); m.Wide {
		t.Error("anything widened")
	}
	if m := vent.expect(TypeRoom); m.Wide {
		t.Error("vent widened, though anything is its mood too")
	}
}
