package realtime

import (
	"testing"
	"time"

	"app/domain/call"
	"app/domain/chat"
	"app/domain/game"
	"app/domain/level"
)

// reach gives the room of a the turns of level l.
func reach(t *testing.T, h *Hub, a string, l level.Level) {
	t.Helper()
	rm := h.roomOf(a)
	done := make(chan struct{})
	rm.do(func() {
		t0 := time.Now().Add(-time.Hour)
		for i := rm.turns.Count(); i < level.Thresholds[l]; i++ {
			rm.turns.RecordLength(chat.Seat(i%2), 5, t0.Add(time.Duration(i)*5*time.Second))
		}
		close(done)
	})
	<-done
}

// calls reads the next call state of each phone.
func calls(a, b *phone) (*CallView, *CallView) {
	return a.expect(TypeCall).Call, b.expect(TypeCall).Call
}

// liveCall has a ring b, and b pick up.
func liveCall(t *testing.T, a, b *phone) {
	t.Helper()
	a.send(Message{Type: TypeCall, Act: "ask"})
	if va, vb := calls(a, b); va.State != "ringing" || va.By != "me" || vb.By != "them" {
		t.Fatalf("ringing: %+v / %+v", va, vb)
	}
	b.send(Message{Type: TypeCall, Act: "yes"})
	if va, vb := calls(a, b); va.State != "live" || vb.State != "live" || va.Gen != 1 || vb.By != "them" {
		t.Fatalf("live: %+v / %+v", va, vb)
	}
}

func TestVideoCallsOpenAtLevelFour(t *testing.T) {
	h, base := testHub(t)
	a, _ := pair(t, base)
	reach(t, h, "device-a", level.Friends)

	a.send(Message{Type: TypeCall, Act: "ask"})
	if m := a.expect(TypeError); m.Reason != ErrInvalid {
		t.Fatalf("a call at Lv 3 got %+v", m)
	}
}

func TestACallPassesSignalsOnlyForItsConnection(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	reach(t, h, "device-a", level.Close)
	liveCall(t, a, b)

	a.send(Message{Type: TypeSignal, Gen: 1, Signal: `{"sdp":"offer"}`})
	if m := b.expect(TypeSignal); m.Signal != `{"sdp":"offer"}` || m.Gen != 1 {
		t.Fatalf("the signal: %+v", m)
	}
	a.send(Message{Type: TypeSignal, Gen: 7, Signal: `{"ice":"stale"}`}) // dropped
	b.send(Message{Type: TypeCall, Act: "restart", Gen: 1})
	if va, vb := calls(a, b); va.Gen != 2 || vb.Gen != 2 {
		t.Fatalf("restart: %+v / %+v", va, vb)
	}

	b.send(Message{Type: TypeSay, ID: "m1", Text: "keliatan"})
	b.expect(TypeMsg)
	a.expect(TypeMsg)
	a.send(Message{Type: TypeCall, Act: "end"})
	va, vb := calls(a, b)
	if va.State != "" || len(va.Past) != 1 || va.Past[0].After != 1 || len(vb.Past) != 1 {
		t.Fatalf("ended: %+v / %+v", va, vb)
	}
}

func TestACallComesBackAfterAReconnectAndEndsWithTheChat(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	reach(t, h, "device-a", level.Close)
	liveCall(t, a, b)

	b.ws.CloseNow()
	a.expect(TypeAway)
	b = dial(t, base, "device-b", "SG")
	b.expect(TypeRoom)
	if m := b.expect(TypeCall); m.Call.State != "live" || m.Call.Gen != 1 || m.Call.By != "them" {
		t.Fatalf("the call after a reconnect: %+v", m.Call)
	}
	a.expect(TypeBack)

	a.send(Message{Type: TypeLeave})
	a.expect(TypeEnded) // the one who left hears it first
	for _, c := range []*phone{a, b} {
		if m := c.expect(TypeCall); m.Call.State != "" || len(m.Call.Past) != 1 {
			t.Fatalf("the call when the chat ended: %+v", m.Call)
		}
	}
	b.expect(TypeEnded)
	if b.send(Message{Type: TypeSignal, Gen: 1, Signal: "x"}); h.roomOf("device-b") != nil {
		t.Fatal("the room outlived the chat")
	}
}

func TestAnUnansweredCallRingsOut(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	reach(t, h, "device-a", level.Close)
	a.send(Message{Type: TypeCall, Act: "ask"})
	calls(a, b)

	rm := h.roomOf("device-a")
	rm.do(func() { rm.ringOut(rm.call.At.Add(call.RingFor)) })
	if va, vb := calls(a, b); va.State != "" || vb.State != "" || len(va.Past) != 0 {
		t.Fatalf("rang out: %+v / %+v", va, vb)
	}
}

func TestLiveVoiceDuringAduGameWorksAtLevelThree(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	reach(t, h, "device-a", level.Friends)

	// Refused before an Adu game is active.
	a.send(Message{Type: TypeCall, Act: "voice"})
	if e := a.expect(TypeError); e.Reason != ErrInvalid {
		t.Fatalf("outside game = %+v, want invalid", e)
	}

	// Start Four in a Row at Lv 3, then ask for live voice.
	a.send(Message{Type: TypeGame, Act: "invite", Game: string(game.Four)})
	a.expect(TypeGame)
	b.expect(TypeGame)
	b.send(Message{Type: TypeGame, Act: "yes"})
	a.expect(TypeGame)
	b.expect(TypeGame)

	a.send(Message{Type: TypeCall, Act: "voice"})
	if va, vb := calls(a, b); va.State != "ringing" || !va.Audio || va.By != "me" || vb.By != "them" {
		t.Fatalf("voice ring: %+v / %+v", va, vb)
	}
	b.send(Message{Type: TypeCall, Act: "yes"})
	if va, vb := calls(a, b); va.State != "live" || !va.Audio || !vb.Audio || va.Gen != 1 {
		t.Fatalf("voice live: %+v / %+v", va, vb)
	}
	a.send(Message{Type: TypeCall, Act: "end"})
	if va, vb := calls(a, b); va.State != "" || len(va.Past) != 0 || vb.State != "" {
		t.Fatalf("voice ended: %+v / %+v", va, vb)
	}
}
