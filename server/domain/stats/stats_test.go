package stats_test

import (
	"testing"
	"time"

	"app/domain/stats"
)

func TestDaysAreInWesternIndonesiaTime(t *testing.T) {
	late := time.Date(2026, 12, 13, 18, 30, 0, 0, time.UTC) // 01:30 WIB
	if got := stats.Day(late); got != "2026-12-14" {
		t.Errorf("got %s", got)
	}
}

func TestAnEndedChatIsCounted(t *testing.T) {
	quick := stats.Ended(1, 10*time.Second, true)
	if quick[stats.QuickSkips] != 1 || quick["ended_at_lv1"] != 1 || quick["length_under_1m"] != 1 {
		t.Errorf("a quick skip: %v", quick)
	}
	if gone := stats.Ended(1, 10*time.Second, false); gone[stats.QuickSkips] != 0 {
		t.Error("someone who dropped didn't skip")
	}
	long := stats.Ended(3, 20*time.Minute, true)
	if long[stats.QuickSkips] != 0 || long["length_15_40m"] != 1 || long[stats.ChatSeconds] != 1200 {
		t.Errorf("a long chat: %v", long)
	}
}
