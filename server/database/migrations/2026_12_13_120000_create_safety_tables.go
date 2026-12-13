package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Device IDs in these tables are hashed (models.Safety): never the raw ID.
func createSafetyTables(ctx context.Context) error {
	err := schema.Create(ctx, "blocks", func(table *schema.Blueprint) {
		table.ID()
		table.String("device").Length(64)
		table.String("other").Length(64)
		table.Timestamp("created_at")

		table.Unique("device", "other")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "reports", func(table *schema.Blueprint) {
		table.ID()
		table.String("reporter").Length(64)
		table.String("reported").Length(64)
		table.String("reason").Length(16)
		table.JSON("messages")
		table.Timestamp("created_at")

		table.Index("reported", "created_at")
		table.Index("created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "bans", func(table *schema.Blueprint) {
		table.ID()
		table.String("device").Length(64)
		table.Timestamp("until")
		table.Timestamp("created_at")

		table.Index("device", "until")
	})
}
