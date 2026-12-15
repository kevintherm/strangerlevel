package call_test

import (
	"testing"
	"time"

	"app/domain/call"
)

func TestARingingCallIsPickedUpOrRefused(t *testing.T) {
	now := time.Now()
	var c call.Call
	if !c.Ask(0, now) || c.State != call.Ringing {
		t.Fatalf("ask: %+v", c)
	}
	if c.Answer(0, true, now) {
		t.Fatal("the asker answered their own call")
	}
	if !c.Answer(1, false, now) || c.State != call.None {
		t.Fatalf("no: %+v", c)
	}
	c.Ask(1, now)
	if !c.Ask(0, now) || c.State != call.Live || c.Gen != 1 || c.From != 1 {
		t.Fatalf("two asks should meet: %+v", c)
	}
}

func TestACallRingsOutAndEndsWithItsLength(t *testing.T) {
	now := time.Now()
	var c call.Call
	c.Ask(0, now)
	if c.Missed(now.Add(time.Second)) {
		t.Fatal("missed too early")
	}
	if !c.Missed(now.Add(call.RingFor)) || c.State != call.None {
		t.Fatalf("missed: %+v", c)
	}
	c.Ask(0, now)
	c.Answer(1, true, now)
	d, ok := c.End(7, now.Add(90*time.Second))
	if !ok || d != 90*time.Second || len(c.Past) != 1 || c.Past[0] != (call.Past{After: 7, Ms: 90000}) {
		t.Fatalf("end: %v %+v", d, c)
	}
	if _, ok := c.End(7, now); ok {
		t.Fatal("ended twice")
	}
}

func TestSignalsNeedTheCurrentConnection(t *testing.T) {
	now := time.Now()
	var c call.Call
	if c.Signal(0, 10) {
		t.Fatal("a signal before the call")
	}
	c.Ask(0, now)
	c.Answer(1, true, now)
	if !c.Signal(1, 10) || c.Signal(1, call.MaxSignal+1) || c.Signal(2, 10) {
		t.Fatal("signal checks")
	}
	if c.Restart(0) || !c.Restart(1) || c.Gen != 2 || !c.Signal(2, 10) {
		t.Fatalf("restart: %+v", c)
	}
	if c.OverLimit(now.Add(call.MaxDuration - time.Second)) {
		t.Fatal("over limit too early")
	}
	if !c.OverLimit(now.Add(call.MaxDuration)) {
		t.Fatal("expected over limit at MaxDuration")
	}
}
