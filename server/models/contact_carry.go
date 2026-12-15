package models

import (
	"context"
	"encoding/json"
	"maps"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/realtime"
)

func (c *Contacts) Carry(id int, notes []realtime.Note, seqs map[int]int) {
	added := map[int]int{}
	err := db.Transaction(c.ctx, func(ctx context.Context) error {
		k, err := db.SelectOne[contact](ctx, "select * from contacts where id = ?", id)
		if err != nil {
			return err
		}
		last := 0
		for _, n := range notes {
			if _, done := seqs[n.Seq]; done {
				continue
			}
			sides := map[string]string{}
			for who, emoji := range n.Reacts {
				sides[string('0'+rune(k.side(who)))] = emoji
			}
			raw, _ := json.Marshal(sides)
			re, ok := seqs[n.Re]
			if !ok {
				re = added[n.Re] // 0 when the quoted message wasn't kept
			}
			last, err = db.SelectOne[int](ctx, `insert into contact_messages (contact_id, side, client_id, text, ms, audio, re, reacts, created_at)
				values (?, ?, ?, ?, ?, ?, ?, ?, ?) returning id`, id, int(k.side(n.By)), n.ID, n.Text, n.Ms, n.Audio, re, string(raw), n.At)
			if err != nil {
				return err
			}
			added[n.Seq] = last
		}
		if last == 0 {
			return nil
		}
		// Both saw these in the stranger chat: they aren't new to either.
		_, err = db.Exec(ctx, "update contacts set read_a = max(read_a, ?), read_b = max(read_b, ?), updated_at = ? where id = ?",
			last, last, date.Now(ctx), id)

		return err
	})
	if err != nil {
		c.fail("keep a saved chat", err)
		return
	}
	maps.Copy(seqs, added)
}
