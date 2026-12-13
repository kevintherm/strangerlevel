package models

import (
	"context"
	"sync"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/domain/stats"
	"app/realtime"
)

// Stats keeps the day's counts in memory and adds them to the database
// every minute, and once more at shutdown.
type Stats struct {
	ctx     context.Context // carries the application, and so the database
	mu      sync.Mutex
	pending map[[2]string]int // day and name
}

func NewStats(ctx context.Context) *Stats {
	return &Stats{ctx: ctx, pending: map[[2]string]int{}}
}

var _ realtime.Counter = (*Stats)(nil)

func (s *Stats) Add(name string, n int) {
	if n == 0 {
		return
	}
	day := stats.Day(date.Now(s.ctx))
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending[[2]string{day, name}] += n
}

// Flush writes the counts so far. Counts it couldn't write wait for the next try.
func (s *Stats) Flush(ctx context.Context) error {
	s.mu.Lock()
	pending := s.pending
	s.pending = map[[2]string]int{}
	s.mu.Unlock()
	if len(pending) == 0 {
		return nil
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		for key, n := range pending {
			_, err := db.Exec(ctx, "insert into daily_stats (day, name, value) values (?, ?, ?) on conflict (day, name) do update set value = value + excluded.value",
				key[0], key[1], n)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.mu.Lock()
		for key, n := range pending {
			s.pending[key] += n
		}
		s.mu.Unlock()
	}

	return err
}

// DayStats is one day's counts.
type DayStats struct {
	Day    string
	Counts map[string]int
}

// RecentStats returns the counts of the last days, newest first.
func RecentStats(ctx context.Context, days int) ([]DayStats, error) {
	type row struct {
		Day   string
		Name  string
		Value int
	}
	since := stats.Day(date.Now(ctx).AddDate(0, 0, 1-days))
	rows, err := db.Select[row](ctx, "select day, name, value from daily_stats where day >= ? order by day desc, name", since)
	if err != nil {
		return nil, err
	}

	var out []DayStats
	for _, r := range rows {
		if len(out) == 0 || out[len(out)-1].Day != r.Day {
			out = append(out, DayStats{Day: r.Day, Counts: map[string]int{}})
		}
		out[len(out)-1].Counts[r.Name] = r.Value
	}

	return out, nil
}
