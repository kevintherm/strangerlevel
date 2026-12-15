package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The admin dashboard: who may open it (an owner from logins: a hashed
// Google account or device), the one-time links that let them in, and what
// the admin did with a report or a ban.
func createAdminTables(ctx context.Context) error {
	err := schema.Create(ctx, "admins", func(table *schema.Blueprint) {
		table.String("who").Length(80).Primary()
		table.Timestamp("created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "admin_links", func(table *schema.Blueprint) {
		table.String("code").Length(64).Primary() // hashed
		table.Timestamp("until")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "reports", func(table *schema.Blueprint) {
		table.String("status").Length(16).Default("") // "", banned or ignored
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "bans", func(table *schema.Blueprint) {
		table.String("source").Length(16).Default("auto") // auto or admin
		table.String("reason").Length(16).Default("")
	})
}
