package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// One row per counter per day (domain/stats). Counts only, nothing else.
func createDailyStatsTable(ctx context.Context) error {
	return schema.Create(ctx, "daily_stats", func(table *schema.Blueprint) {
		table.ID()
		table.String("day").Length(10)
		table.String("name").Length(32)
		table.Integer("value").Default(0)

		table.Unique("day", "name")
	})
}
