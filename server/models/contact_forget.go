package models

import (
	"context"
	"encoding/json"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/domain/chat"
	"app/realtime"
)

var errRefused = errors.New("not this person's contact")

// ReportedNotes is how many of a contact's last messages a report keeps.
const ReportedNotes = 20

func (c *Contacts) Forget(who string, id int, punish, reason string) (string, bool) {
	var other string
	err := db.Transaction(c.ctx, func(ctx context.Context) error {
		k, ok := c.own(ctx, who, id)
		if !ok {
			return errRefused
		}
		s := k.side(who)
		other = k.owner(s.Other())
		mine, theirs := [2]string{k.DeviceA, k.DeviceB}[s], [2]string{k.DeviceA, k.DeviceB}[s.Other()]

		if punish != "" {
			if err := block(ctx, mine, theirs); err != nil {
				return err
			}
		}
		if punish == realtime.TypeReport {
			if err := report(ctx, k, s, mine, theirs, reason); err != nil {
				return err
			}
		}
		if _, err := db.Exec(ctx, "delete from contact_messages where contact_id = ?", id); err != nil {
			return err
		}
		_, err := db.Exec(ctx, "delete from contacts where id = ?", id)

		return err
	})
	if err != nil && err != errRefused {
		c.fail("forget a contact", err)
	}

	return other, err == nil
}

// report keeps the contact chat's last messages: unlike a stranger's chat,
// it was never encrypted.
func report(ctx context.Context, k contact, s chat.Seat, by, against, reason string) error {
	rows, err := db.Select[note](ctx, "select "+noteColumns+" from contact_messages where contact_id = ? order by id desc limit ?", k.ID, ReportedNotes)
	if err != nil {
		return err
	}
	kept := make([]realtime.ReportedMessage, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		from := "reported"
		if chat.Seat(rows[i].Side) == s {
			from = "reporter"
		}
		text := rows[i].Text
		if rows[i].Ms > 0 {
			text = "[voice note]"
		}
		kept = append(kept, realtime.ReportedMessage{From: from, Text: text, At: rows[i].CreatedAt})
	}
	messages, err := json.Marshal(kept)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	_, err = db.Exec(ctx, "insert into reports (reporter, reported, reason, messages, created_at) values (?, ?, ?, ?, ?)",
		by, against, reason, string(messages), now)
	if err != nil {
		return err
	}

	return banIfReported(ctx, against, now)
}
