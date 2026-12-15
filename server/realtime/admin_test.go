package realtime

import (
	"testing"

	"app/domain/level"
)

func TestTheAdminSeesRunningChatsButNeverWho(t *testing.T) {
	h, base := testHub(t)
	pair(t, base)

	chats := h.Chats("device-b")
	if len(chats) != 1 {
		t.Fatalf("chats = %+v, want one", chats)
	}
	c := chats[0]
	if !c.Mine || c.Level != 1 || c.Turns != 0 || c.Next != level.Thresholds[2] || len(c.Moods) != 1 || c.Moods[0] != "any" {
		t.Errorf("chat = %+v", c)
	}
	for _, d := range c.Devices {
		if d == "device-a" || d == "device-b" || len(d) != 8 {
			t.Errorf("device %q isn't a fingerprint", d)
		}
	}
	if h.Chats("someone-else")[0].Mine {
		t.Error("a chat the admin isn't in is marked theirs")
	}
}

func TestTheAdminMovesAChatUpAndDownALevel(t *testing.T) {
	h, base := testHub(t)
	a, b := pair(t, base)
	ref := h.Chats("")[0].Ref

	if !h.SetTurns(ref, level.Thresholds[3]) {
		t.Fatal("SetTurns refused a running chat")
	}
	for _, p := range []*phone{a, b} {
		if xp := p.expect(TypeXP); xp.Level != 3 || xp.Turns != 40 || xp.Milestone != level.MilestoneLevel {
			t.Fatalf("xp after the jump = %+v", xp)
		}
	}

	a.send(Message{Type: TypeGame, Act: "invite", Game: "chain"})
	if va, _ := both(a, b); va.Phase != "asked" {
		t.Fatalf("the invite at Lv 3 = %+v", va)
	}

	h.SetTurns(ref, 5)
	for _, p := range []*phone{a, b} {
		if xp := p.expect(TypeXP); xp.Level != 1 || xp.Turns != 5 || xp.Milestone != "" {
			t.Fatalf("xp after going down = %+v", xp)
		}
	}
	if va, vb := both(a, b); va.Phase != "none" || vb.Phase != "none" {
		t.Fatalf("the game after going down to Lv 1 = %+v / %+v", va, vb)
	}

	if h.SetTurns(ref, MaxAdminTurns+1) || h.SetTurns("nope", 3) {
		t.Error("SetTurns took too many turns or an unknown chat")
	}
}
