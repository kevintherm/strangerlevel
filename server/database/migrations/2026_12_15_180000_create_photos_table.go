package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Optional user photos for symmetric Lv 1–4 progressive unblur.
// Stores EXIF-stripped sharp (Lv 4) and pre-blurred Lv 1–3 JPEGs per owner.
func createPhotosTable(ctx context.Context) error {
	return schema.Create(ctx, "photos", func(table *schema.Blueprint) {
		table.String("who").Length(80).Primary()
		table.Binary("img")
		table.Binary("lv1")
		table.Binary("lv2")
		table.Binary("lv3")
		table.Timestamp("updated_at")
	})
}
