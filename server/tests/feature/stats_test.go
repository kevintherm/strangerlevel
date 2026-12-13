package feature_test

import (
	"testing"

	"app/domain/stats"
	"app/models"
	"app/tests"
)

func TestCountsAddUpPerDay(t *testing.T) {
	client := tests.New(t)
	s := models.NewStats(client.Context())

	s.Add(stats.ChatsStarted, 1)
	s.Add(stats.ChatsStarted, 1)
	if err := s.Flush(client.Context()); err != nil {
		t.Fatal(err)
	}
	s.Add(stats.ChatsStarted, 1)
	s.Add(stats.VoiceNotes, 2)
	if err := s.Flush(client.Context()); err != nil {
		t.Fatal(err)
	}

	days, err := models.RecentStats(client.Context(), 7)
	if err != nil || len(days) != 1 {
		t.Fatalf("days %+v, %v", days, err)
	}
	if got := days[0].Counts; got[stats.ChatsStarted] != 3 || got[stats.VoiceNotes] != 2 {
		t.Errorf("counts %v", got)
	}
}
