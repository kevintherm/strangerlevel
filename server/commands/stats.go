package commands

import (
	"context"
	"flag"
	"fmt"
	"strconv"

	"go.laravel.com/console"

	"app/domain/stats"
	"app/models"
)

// Stats prints the daily counts: how many chats, how long, how far they got.
type Stats struct {
	days int
}

func (*Stats) Name() string        { return "stats" }
func (*Stats) Description() string { return "Show the daily chat counts" }

func (s *Stats) Flags(flags *flag.FlagSet) {
	flags.IntVar(&s.days, "days", 14, "Show the last `days` days")
}

func (s *Stats) Run(ctx context.Context, c *console.Console) error {
	days, err := models.RecentStats(ctx, s.days)
	if err != nil {
		return err
	}
	if len(days) == 0 {
		c.Info("No chats counted yet.")
		return nil
	}

	headers := []string{"Day (WIB)", "Chats", "Average", "Quick skips", "Dropped", "Came back", "Lv 2", "Lv 3", "Lv 4", "Voice notes"}
	var rows [][]string
	for _, d := range days {
		n := d.Counts
		rows = append(rows, []string{
			d.Day,
			strconv.Itoa(n[stats.ChatsStarted]),
			average(n[stats.ChatSeconds], n[stats.ChatsEnded]),
			strconv.Itoa(n[stats.QuickSkips]),
			strconv.Itoa(n[stats.AwayHeld]),
			strconv.Itoa(n[stats.AwayBack]),
			strconv.Itoa(n[stats.Level(2)] + n[stats.Level(3)] + n[stats.Level(4)]),
			strconv.Itoa(n[stats.Level(3)] + n[stats.Level(4)]),
			strconv.Itoa(n[stats.Level(4)]),
			strconv.Itoa(n[stats.VoiceNotes]),
		})
	}
	c.Table(headers, rows)
	c.Line("Lv columns count ended chats that reached at least that level.")

	return nil
}

// average is the mean chat length, as minutes and seconds.
func average(seconds, chats int) string {
	if chats == 0 {
		return "-"
	}
	avg := seconds / chats

	return fmt.Sprintf("%d:%02d", avg/60, avg%60)
}
