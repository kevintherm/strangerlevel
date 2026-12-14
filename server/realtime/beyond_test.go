package realtime

import (
	"testing"
	"time"

	"app/domain/chat"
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
