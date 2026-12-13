package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A saved room lives only while the server restarts: models.Rooms deletes
// it when it is picked up, or once its hold ran out. Device IDs are hashed,
// the room itself is encrypted with the app key.
func createSavedRoomsTable(ctx context.Context) error {
	return schema.Create(ctx, "saved_rooms", func(table *schema.Blueprint) {
		table.ID()
		table.String("device_a").Length(64)
		table.String("device_b").Length(64)
		table.Text("room")
		table.Timestamp("expires_at")

		table.Index("device_a")
		table.Index("device_b")
		table.Index("expires_at")
	})
}
