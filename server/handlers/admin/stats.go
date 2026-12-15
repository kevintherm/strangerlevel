package admin

import (
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/domain/stats"
	"app/models"
	"app/services"
)

type day struct {
	Day   string `json:"day"`
	Chats int    `json:"chats"`
}

// Stats sums the daily counts of the last 7, 30 or 90 days (?days=), with
// the chats of each day for the chart. The counts reach the database once
// a minute.
func Stats(r *web.Request) *web.Response {
	n, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if n != 7 && n != 90 {
		n = 30
	}
	recent, err := models.RecentStats(r, n)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[string]map[string]int{}
	for _, d := range recent {
		counts[d.Day] = d.Counts
	}

	now := date.Now(r)
	days := make([]day, n)
	sums := map[string]int{}
	for i := range n {
		name := stats.Day(now.AddDate(0, 0, i-n+1))
		days[i] = day{Day: name, Chats: counts[name][stats.ChatsStarted]}
		for k, v := range counts[name] {
			sums[k] += v
		}
	}

	return web.JSON(map[string]any{
		"online":    services.From(r).Realtime.Online(),
		"today":     counts[stats.Day(now)][stats.ChatsStarted],
		"yesterday": counts[stats.Day(now.Add(-24*time.Hour))][stats.ChatsStarted],
		"days":      days,
		"sums":      sums,
	}).WithHeader("Cache-Control", "no-store")
}
