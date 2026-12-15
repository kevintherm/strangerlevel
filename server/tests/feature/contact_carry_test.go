package feature_test

import (
	"testing"
	"time"

	"app/domain/chat"
	"app/models"
	"app/realtime"
	"app/tests"
)

// A saved stranger chat lands in the contact's history, in order, read by
// both, with its replies and reactions, and without counting turns again.
func TestASavedChatIsCarriedIntoTheContactsHistory(t *testing.T) {
	ctx := tests.New(t).Context()
	people := models.NewContacts(ctx)
	id := people.Save(realtime.Saving{Device: "dev-a", Country: "ID"}, realtime.Saving{Device: "dev-b", Country: "SG"}, chat.SavedTurns{Count: 12, Last: 1, Started: true})
	wa, _ := people.Who("dev-a")
	wb, _ := people.Who("dev-b")
	at := time.Now().Add(-time.Minute)

	seqs := map[int]int{}
	people.Carry(id, []realtime.Note{
		{Seq: 1, By: wa, ID: "x1", Text: "halo", At: at},
		{Seq: 2, By: wb, ID: "x2", Text: "hai juga", Re: 1, At: at, Reacts: map[string]string{wa: "🔥"}},
	}, seqs)
	people.Carry(id, []realtime.Note{{Seq: 2, By: wb, ID: "x2", Text: "again"}, {Seq: 3, By: wa, ID: "x3", Text: "lanjut", At: at}}, seqs)

	notes, _, ok := people.History(wa, id, 0)
	if !ok || len(notes) != 3 || notes[0].Text != "halo" || notes[2].Text != "lanjut" {
		t.Fatalf("a's history: %+v", notes)
	}
	if notes[1].By != wb || notes[1].Re != notes[0].Seq || notes[1].Reacts[wa] != "🔥" {
		t.Fatalf("the reply: %+v", notes[1])
	}
	list := people.List(wb)
	if len(list) != 1 || list[0].Unread != 0 || list[0].Turns != 12 || list[0].Last.Text != "lanjut" {
		t.Fatalf("b's list: %+v", list)
	}
}
