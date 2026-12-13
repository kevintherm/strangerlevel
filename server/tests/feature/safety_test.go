package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/domain/safety"
	"app/models"
	"app/realtime"
	"app/tests"
)

func TestABlockWorksBothWays(t *testing.T) {
	client := tests.New(t)
	s := models.NewSafety(client.Context())

	s.Block("a", "b")
	s.Block("a", "b") // twice is fine

	if !s.Blocked("a", "b") || !s.Blocked("b", "a") {
		t.Error("a block must keep both devices apart")
	}
	if s.Blocked("a", "c") {
		t.Error("a blocked only b")
	}
}

func TestThreeDifferentReportersBanADevice(t *testing.T) {
	client := tests.New(t)
	s := models.NewSafety(client.Context())
	report := func(by string) {
		s.Report(realtime.Report{By: by, Against: "x", Reason: safety.Spam,
			Messages: []realtime.ReportedMessage{{From: "reported", Text: "beli followers", At: client.Now()}}})
	}

	report("a")
	report("a") // the same reporter counts once
	report("b")
	if !s.BannedUntil("x").IsZero() {
		t.Fatal("two reporters must not ban")
	}
	if !s.Blocked("a", "x") {
		t.Error("a report must also block")
	}

	report("c")
	until := s.BannedUntil("x")
	if want := client.Now().Add(safety.BanFor); until.Sub(want).Abs() > time.Second {
		t.Errorf("banned until %v, want about %v", until, want)
	}
}

func TestReportersOlderThanTheWindowDontCount(t *testing.T) {
	client := tests.New(t)
	s := models.NewSafety(client.Context())
	report := func(by string) { s.Report(realtime.Report{By: by, Against: "x", Reason: safety.Abuse}) }

	report("a")
	report("b")
	client.Travel(safety.BanWindow + time.Minute)
	report("c")

	if !s.BannedUntil("x").IsZero() {
		t.Error("only one report is within the window")
	}
}

func TestPruningDropsOldReportsAndEndedBans(t *testing.T) {
	client := tests.New(t)
	s := models.NewSafety(client.Context())
	for _, by := range []string{"a", "b", "c"} {
		s.Report(realtime.Report{By: by, Against: "x", Reason: safety.Minor})
	}

	client.Travel(safety.BanFor + time.Hour)
	if err := models.PruneSafety(client.Context()); err != nil {
		t.Fatal(err)
	}

	for _, table := range []string{"reports", "bans"} {
		n, err := db.SelectOne[int64](client.Context(), "select count(*) from "+table)
		if err != nil || n != 0 {
			t.Errorf("%s left: %d (%v)", table, n, err)
		}
	}
	if !s.Blocked("a", "x") {
		t.Error("blocks are kept for good")
	}
}

func TestDeviceIDsAreStoredHashed(t *testing.T) {
	client := tests.New(t)
	models.NewSafety(client.Context()).Block("raw-device-id", "other")

	n, _ := db.SelectOne[int64](client.Context(), "select count(*) from blocks where device = ?", "raw-device-id")
	if n != 0 {
		t.Error("the raw device ID reached the database")
	}
}
