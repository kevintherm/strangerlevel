package realtime

import (
	"sync"
	"testing"
	"time"

	"app/domain/safety"
)

// memorySafety stands in for models.Safety.
type memorySafety struct {
	mu      sync.Mutex
	blocks  map[[2]string]bool
	reports []Report
	bans    map[string]time.Time
}

func newMemorySafety() *memorySafety {
	return &memorySafety{blocks: map[[2]string]bool{}, bans: map[string]time.Time{}}
}

func (s *memorySafety) BannedUntil(device string) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.bans[device]
}

func (s *memorySafety) Blocked(a, b string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.blocks[[2]string{a, b}] || s.blocks[[2]string{b, a}]
}

func (s *memorySafety) Block(by, other string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.blocks[[2]string{by, other}] = true
}

func (s *memorySafety) Report(r Report) {
	s.Block(r.By, r.Against)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reports = append(s.reports, r)
}

func (s *memorySafety) reported() []Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Report(nil), s.reports...)
}

func TestBlockingEndsTheChatAndTheyNeverMeetAgain(t *testing.T) {
	_, base := testHub(t)
	a, b := pair(t, base)

	a.send(Message{Type: TypeBlock})
	if m := a.expect(TypeEnded); m.Reason != EndedBlocked {
		t.Errorf("blocker ended with %q", m.Reason)
	}
	if m := b.expect(TypeEnded); m.Reason != EndedLeft {
		t.Errorf("the blocked one must only hear %q, got %q", EndedLeft, m.Reason)
	}

	a.send(Message{Type: TypeFind})
	a.expect(TypeWaiting)
	b.send(Message{Type: TypeFind})
	b.expect(TypeWaiting) // not matched with a

	c := dial(t, base, "device-c", "MY")
	c.send(Message{Type: TypeFind})
	c.expect(TypeRoom) // with a, the first one waiting
	a.expect(TypeRoom)
}

func TestAReportKeepsTheFirstMessagesAndBlocks(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	a.send(Message{Type: TypeSay, ID: "a1", Text: "halo"})
	a.expect(TypeMsg)
	a.expect(TypeXP)
	b.expect(TypeMsg)
	b.expect(TypeXP)

	b.send(Message{Type: TypeReport, Reason: "boring"})
	if m := b.expect(TypeError); m.Reason != ErrInvalid {
		t.Errorf("an unknown reason got %+v", m)
	}

	b.send(Message{Type: TypeReport, Reason: safety.Abuse})
	if m := b.expect(TypeEnded); m.Reason != EndedReported {
		t.Errorf("reporter ended with %q", m.Reason)
	}
	if m := a.expect(TypeEnded); m.Reason != EndedLeft {
		t.Errorf("the reported one must only hear %q, got %q", EndedLeft, m.Reason)
	}

	got := h.safety.(*memorySafety).reported()
	if len(got) != 1 || got[0].By != "device-b" || got[0].Against != "device-a" || got[0].Reason != safety.Abuse {
		t.Fatalf("reports = %+v", got)
	}
	if ms := got[0].Messages; len(ms) != 1 || ms[0].From != "reported" || ms[0].Text != "halo" {
		t.Errorf("kept messages = %+v", ms)
	}
	if !h.safety.Blocked("device-a", "device-b") {
		t.Error("a report must also block")
	}
}

func TestReportingStillWorksAfterThePartnerLeft(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	a.send(Message{Type: TypeLeave})
	a.expect(TypeEnded)
	b.expect(TypeEnded)

	b.send(Message{Type: TypeReport, Reason: safety.Spam})
	if m := b.expect(TypeEnded); m.Reason != EndedReported {
		t.Errorf("got %+v", m)
	}
	if got := h.safety.(*memorySafety).reported(); len(got) != 1 || got[0].Against != "device-a" {
		t.Errorf("reports = %+v", got)
	}

	// Once b looks for someone new, that chat can't be reported any more.
	b.send(Message{Type: TypeFind})
	b.expect(TypeWaiting)
	b.send(Message{Type: TypeBlock})
	b.expect(TypeError)
}

func TestABannedDeviceCantLook(t *testing.T) {
	h, base := testHub(t)
	until := time.Now().Add(time.Hour)
	h.safety.(*memorySafety).bans["device-a"] = until

	a := dial(t, base, "device-a", "ID")
	a.send(Message{Type: TypeFind})
	if m := a.expect(TypeBanned); m.Until != until.UnixMilli() {
		t.Errorf("banned until %d, want %d", m.Until, until.UnixMilli())
	}
}
