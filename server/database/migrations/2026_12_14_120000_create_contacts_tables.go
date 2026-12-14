package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Contacts belong to an owner: a hashed device ("d:…"), or once signed in
// with Google a hashed Google account ID ("g:…"). Never a raw ID, an email
// or a name. A contact's chat is kept readable (owner's call, 2026-12-14).
func createContactsTables(ctx context.Context) error {
	err := schema.Create(ctx, "logins", func(table *schema.Blueprint) {
		table.ID()
		table.String("device").Length(64).Unique()
		table.String("account").Length(80)
		table.Timestamp("created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "contacts", func(table *schema.Blueprint) {
		table.ID()
		table.String("a").Length(80)
		table.String("b").Length(80)
		table.String("device_a").Length(64) // for blocking: matching knows only devices
		table.String("device_b").Length(64)
		table.String("name_a").Length(200).Default("") // what a calls b
		table.String("name_b").Length(200).Default("")
		table.String("country_a").Length(2).Default("")
		table.String("country_b").Length(2).Default("")
		table.Integer("turns").Default(0)
		table.TinyInteger("last_side").Default(0)
		table.Timestamp("last_turn_at").Nullable()
		table.BigInteger("read_a").Default(0) // the last message each has seen
		table.BigInteger("read_b").Default(0)
		table.Timestamp("created_at")
		table.Timestamp("updated_at") // the last message, for sorting

		table.Index("a")
		table.Index("b")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "contact_messages", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("contact_id")
		table.TinyInteger("side")
		table.String("client_id").Length(64)
		table.Text("text")
		table.Integer("ms").Default(0)
		table.Binary("audio").Nullable()
		table.BigInteger("re").Default(0)
		table.Text("reacts").Default("")
		table.Timestamp("created_at")

		table.Index("contact_id", "id")
		table.Unique("contact_id", "side", "client_id")
	})
}
