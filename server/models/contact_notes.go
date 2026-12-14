package models

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/domain/chat"
	"app/domain/level"
	"app/realtime"
)

// HistoryPage is how many messages of a contact's chat one history holds.
const HistoryPage = 50

// Every column of contact_messages but the audio, which is fetched apart.
const noteColumns = "id, contact_id, side, client_id, text, ms, re, reacts, created_at"

type note struct {
	ID        int
	ContactID int
	Side      int
	ClientID  string
	Text      string
	Ms        int
	Re        int
	Reacts    string // JSON: side ("0", "1") to emoji
	CreatedAt time.Time
}

func (n note) note(k contact) realtime.Note {
	out := realtime.Note{Seq: n.ID, By: k.owner(chat.Seat(n.Side)), ID: n.ClientID, Text: n.Text, Ms: n.Ms, Re: n.Re, At: n.CreatedAt}
	for side, emoji := range reacts(n.Reacts) {
		if out.Reacts == nil {
			out.Reacts = map[string]string{}
		}
		out.Reacts[k.owner(chat.Seat(side[0]-'0'))] = emoji
	}

	return out
}

func reacts(raw string) map[string]string {
	m := map[string]string{}
	_ = json.Unmarshal([]byte(raw), &m)

	return m
}

func (c *Contacts) History(who string, id, before int) ([]realtime.Note, bool, bool) {
	k, ok := c.own(c.ctx, who, id)
	if !ok {
		return nil, false, false
	}
	rows, err := db.Select[note](c.ctx, "select "+noteColumns+" from contact_messages where contact_id = ? and (? = 0 or id < ?) order by id desc limit ?",
		id, before, before, HistoryPage+1)
	if err != nil {
		c.fail("read a contact's chat", err)
	}
	more := len(rows) > HistoryPage
	rows = rows[:min(len(rows), HistoryPage)]
	slices.Reverse(rows)
	notes := make([]realtime.Note, len(rows))
	for i, n := range rows {
		notes[i] = n.note(k)
	}

	return notes, more, true
}

func (c *Contacts) Post(who string, id int, n realtime.Note) (realtime.Posted, bool) {
	var out realtime.Posted
	err := db.Transaction(c.ctx, func(ctx context.Context) error {
		k, ok := c.own(ctx, who, id)
		if !ok || (n.Re != 0 && !c.has(ctx, id, n.Re)) {
			return errRefused
		}
		s := k.side(who)
		out.Other = k.owner(s.Other())
		if old, err := db.SelectOne[note](ctx, "select "+noteColumns+" from contact_messages where contact_id = ? and side = ? and client_id = ?", id, int(s), n.ID); err == nil {
			out.Note = old.note(k) // a resend: confirm it again
			return nil
		}

		now := date.Now(ctx)
		turns := k.turns()
		before := turns.Count()
		if n.Ms > 0 {
			out.Counted = turns.RecordLength(s, chat.MinTurnLength, now)
		} else {
			out.Counted = turns.Record(s, n.Text, now)
		}
		seq, err := db.SelectOne[int](ctx, `insert into contact_messages (contact_id, side, client_id, text, ms, audio, re, created_at)
			values (?, ?, ?, ?, ?, ?, ?, ?) returning id`, id, int(s), n.ID, n.Text, n.Ms, n.Audio, n.Re, now)
		if err != nil {
			return err
		}
		saved := turns.Save()
		_, err = db.Exec(ctx, `update contacts set turns = ?, last_side = ?, last_turn_at = ?, updated_at = ?,
			read_a = case when ? = 0 then ? else read_a end, read_b = case when ? = 1 then ? else read_b end where id = ?`,
			saved.Count, int(saved.Last), saved.LastAt, now, int(s), seq, int(s), seq, id)
		out.Note = realtime.Note{Seq: seq, By: who, ID: n.ID, Text: n.Text, Ms: n.Ms, Re: n.Re, At: now}
		out.XP = realtime.Message{Type: realtime.TypeXP, Contact: id, Level: int(turns.Level()), Turns: turns.Count(),
			Start: turns.Start(), Next: turns.Next(), Milestone: level.Milestone(before, turns.Count())}

		return err
	})
	if err != nil && err != errRefused {
		c.fail("keep a contact's message", err)
	}

	return out, err == nil
}

func (c *Contacts) has(ctx context.Context, id, seq int) bool {
	n, err := db.SelectOne[int](ctx, "select count(*) from contact_messages where id = ? and contact_id = ?", seq, id)

	return err == nil && n > 0
}

func (c *Contacts) React(who string, id, seq int, emoji string) (string, bool) {
	k, ok := c.own(c.ctx, who, id)
	if !ok {
		return "", false
	}
	raw, err := db.SelectOne[string](c.ctx, "select reacts from contact_messages where id = ? and contact_id = ?", seq, id)
	if err != nil {
		return "", false
	}
	m, side := reacts(raw), string('0'+rune(k.side(who)))
	if emoji == "" {
		delete(m, side)
	} else {
		m[side] = emoji
	}
	out, _ := json.Marshal(m)
	if _, err := db.Exec(c.ctx, "update contact_messages set reacts = ? where id = ?", string(out), seq); err != nil {
		c.fail("react in a contact's chat", err)
		return "", false
	}

	return k.owner(k.side(who).Other()), true
}

// Voice is a voice note's bundle, for one of the two people it belongs to.
func Voice(ctx context.Context, who string, seq int) ([]byte, bool) {
	audio, err := db.SelectOne[[]byte](ctx, `select m.audio from contact_messages m join contacts k on k.id = m.contact_id
		where m.id = ? and m.ms > 0 and (k.a = ? or k.b = ?)`, seq, who, who)

	return audio, err == nil && len(audio) > 0
}
