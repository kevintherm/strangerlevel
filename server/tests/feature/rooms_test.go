package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/domain/chat"
	"app/models"
	"app/realtime"
	"app/tests"
)

func TestASavedRoomIsTakenBackOnce(t *testing.T) {
	client := tests.New(t)
	rooms := models.NewRooms(client.Context())
	until := client.Now().Add(5 * time.Minute)
	saved := realtime.SavedRoom{
		ID:    "r1",
		Seats: [2]realtime.SavedSeat{{Device: "a", Country: "ID", Until: until}, {Device: "b", Country: "SG", Until: until}},
		Turns: chat.SavedTurns{Count: 3},
		Log:   chat.SavedLog{Last: 1, Entries: []chat.Entry{{Seq: 1, Text: "rahasia kecil"}}},
	}
	if err := rooms.Save([]realtime.SavedRoom{saved}); err != nil {
		t.Fatal(err)
	}

	stored, err := db.SelectOne[string](client.Context(), "select room from saved_rooms")
	if err != nil || strings.Contains(stored, "rahasia") || strings.Contains(stored, "r1") {
		t.Fatalf("a saved room must be encrypted: %q, %v", stored, err)
	}

	got, ok := rooms.Take("b")
	if !ok || got.ID != "r1" || got.Turns.Count != 3 || got.Log.Entries[0].Text != "rahasia kecil" {
		t.Fatalf("took %+v, %v", got, ok)
	}
	if _, ok := rooms.Take("a"); ok {
		t.Error("a room can be taken back only once")
	}
}

func TestASavedRoomNobodyCameBackToExpires(t *testing.T) {
	client := tests.New(t)
	rooms := models.NewRooms(client.Context())
	gone := client.Now().Add(-time.Second)
	_ = rooms.Save([]realtime.SavedRoom{{ID: "r1", Seats: [2]realtime.SavedSeat{{Device: "a", Until: gone}, {Device: "b", Until: gone}}}})

	if _, ok := rooms.Take("a"); ok {
		t.Error("an expired room came back")
	}
	if err := models.PruneRooms(client.Context()); err != nil {
		t.Fatal(err)
	}
	if n, _ := db.SelectOne[int64](client.Context(), "select count(*) from saved_rooms"); n != 0 {
		t.Errorf("%d expired rooms left", n)
	}
}
