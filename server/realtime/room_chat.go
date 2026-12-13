package realtime

import (
	"time"

	"app/domain/chat"
	"app/domain/level"
)

// handle runs a phone's say, resume, leave, block or report in the room's goroutine.
func (r *room) handle(c *conn, m Message) {
	r.do(func() {
		s, i := r.seatOf(c.device)
		if s == nil || s.conn != c {
			return
		}

		switch m.Type {
		case TypeSay:
			r.say(i, m, time.Now())
		case TypeResume:
			for _, e := range r.log.After(m.After) {
				r.send(i, r.message(e, i))
			}
		case TypeLeave:
			r.send(i, Message{Type: TypeEnded, Reason: EndedSelf})
			r.end(i.Other(), EndedLeft)
		case TypeBlock, TypeReport:
			reason := punish(r.hub.safety, s.device, r.after(i), m)
			if reason == "" {
				r.send(i, Message{Type: TypeError, Reason: ErrInvalid})
				return
			}
			r.send(i, Message{Type: TypeEnded, Reason: reason})
			r.end(i.Other(), EndedLeft)
		}
	})
}

func (r *room) say(from chat.Seat, m Message, now time.Time) {
	refuse := func(reason string) {
		r.send(from, Message{Type: TypeError, Reason: reason, ID: m.ID})
	}

	switch {
	case len(m.ID) > 64 || !chat.ValidText(m.Text):
		refuse(ErrInvalid)
		return
	case !r.turns.Level().Allows(level.Text):
		refuse(ErrInvalid)
		return
	case !r.seats[from].limit.Allow(now):
		refuse(ErrSlowDown)
		return
	}

	e, added := r.log.Add(from, m.ID, m.Text, now)
	if !added {
		r.send(from, r.message(e, from)) // a resend: confirm it again
		return
	}

	before := r.turns.Count()
	counted := r.turns.Record(from, m.Text, now)
	xp := r.xp()
	xp.Milestone = level.Milestone(before, r.turns.Count())
	for _, to := range []chat.Seat{from, from.Other()} {
		r.send(to, r.message(e, to))
		if counted {
			r.send(to, xp)
		}
	}
}

// message is e as the person in seat to sees it.
func (r *room) message(e chat.Entry, to chat.Seat) Message {
	m := Message{Type: TypeMsg, Seq: e.Seq, Text: e.Text, At: e.At.UnixMilli(), From: "them"}
	if e.From == to {
		m.From, m.ID = "me", e.ID
	}

	return m
}

func (r *room) xp() Message {
	return Message{Type: TypeXP, Level: int(r.turns.Level()), Turns: r.turns.Count(), Start: r.turns.Start(), Next: r.turns.Next()}
}

// sendState tells the person in seat i where the chat stands.
func (r *room) sendState(i chat.Seat) {
	partner := r.seats[i.Other()]
	m := r.xp()
	m.Type, m.Country, m.Seq = TypeRoom, partner.country, r.log.Last()
	if partner.conn == nil {
		m.Until = partner.until.UnixMilli()
	}
	r.send(i, m)
}
