package realtime

import (
	"time"

	"app/domain/chat"
	"app/domain/level"
	"app/domain/safety"
	"app/domain/stats"
)

// handle runs a phone's room message (chat, games, call) in the room's goroutine.
func (r *room) handle(c *conn, m Message) {
	r.do(func() {
		s, i := r.seatOf(c.device)
		if s == nil || s.conn != c {
			return
		}

		switch m.Type {
		case TypeSay:
			r.say(i, m, time.Now())
		case TypeVoice:
			r.voice(i, m, time.Now())
		case TypeReact:
			r.react(i, m, time.Now())
		case TypeSave, TypeUnsave:
			r.offerFrom(i, m.Type == TypeSave)
		case TypeGame:
			r.gameFrom(i, m, time.Now())
		case TypeInk:
			r.inkFrom(i, m.Ink, time.Now())
		case TypeCall:
			r.callFrom(i, m, time.Now())
		case TypeSignal:
			r.signalFrom(i, m)
		case TypeKeep:
			r.keepFrom(i, m.Key)
		case TypeKey:
			r.shareKey(i, m.Key)
		case TypeResume:
			r.resume(i, m.After)
		case TypeLeave:
			r.send(i, Message{Type: TypeEnded, Reason: EndedSelf})
			r.end(i.Other(), EndedLeft)
		case TypeBlock, TypeReport:
			reason := punish(r.hub.safety, s.device, r.after(i), m)
			if reason == "" {
				r.send(i, Message{Type: TypeError, Reason: ErrInvalid})
				return
			}
			r.hub.count.Add(map[string]string{TypeBlock: stats.Blocks, TypeReport: stats.Reports}[m.Type], 1)
			r.send(i, Message{Type: TypeEnded, Reason: reason})
			r.end(i.Other(), EndedLeft)
		}
	})
}

func (r *room) shareKey(from chat.Seat, key string) {
	if !chat.ValidKey(key) {
		r.send(from, Message{Type: TypeError, Reason: ErrInvalid})
		return
	}
	s := r.seats[from]
	if s.key != "" {
		if s.key != key {
			r.send(from, Message{Type: TypeError, Reason: ErrInvalid})
		}
		return
	}
	s.key = key
	r.send(from.Other(), Message{Type: TypeKey, Key: key})
}

func (r *room) say(from chat.Seat, m Message, now time.Time) {
	refuse := func(reason string) {
		r.send(from, Message{Type: TypeError, Reason: reason, ID: m.ID})
	}
	if len(m.ID) > 64 || !r.turns.Level().Allows(level.Text) || !r.validReply(m.Re) {
		refuse(ErrInvalid)
		return
	}
	if e, ok := r.log.Find(from, m.ID); ok {
		r.send(from, r.message(e, from)) // a resend: confirm it again
		return
	}

	var (
		e       chat.Entry
		counted bool
		before  = r.turns.Count()
	)
	if m.Cipher != "" || m.IV != "" {
		plainBytes, ok := chat.ValidCipher(m.Cipher, m.IV)
		switch {
		case m.Text != "" || !ok || r.log.Last() < chat.Plain || !r.keysReady():
			refuse(ErrInvalid)
			return
		case !r.seats[from].limit.Allow(now):
			refuse(ErrSlowDown)
			return
		}
		e, _ = r.log.AddCipher(from, m.ID, m.Cipher, m.IV, now)
		counted = r.turns.RecordLength(from, chat.EffectiveLength(m.Len, plainBytes), now)
	} else {
		switch {
		case !chat.ValidText(m.Text):
			refuse(ErrInvalid)
			return
		case r.log.Last() < chat.Plain && safety.Filtered(m.Text):
			refuse(ErrFiltered)
			return
		case r.log.Last() >= chat.Plain && r.hasAnyKey():
			refuse(ErrEncrypt)
			return
		case !r.seats[from].limit.Allow(now):
			refuse(ErrSlowDown)
			return
		}
		e, _ = r.log.Add(from, m.ID, m.Text, now)
		counted = r.turns.Record(from, m.Text, now)
	}

	r.deliver(r.log.Quote(e.Seq, m.Re), counted, before)
}

// deliver sends a new entry to both people, then the XP when it counted.
func (r *room) deliver(e chat.Entry, counted bool, before int) {
	xp := r.xp()
	xp.Milestone = level.Milestone(before, r.turns.Count())
	for _, to := range []chat.Seat{e.From, e.From.Other()} {
		r.send(to, r.message(e, to))
		if counted {
			r.send(to, xp)
		}
	}
	r.carry()
}

// message is e as the person in seat to sees it.
func (r *room) message(e chat.Entry, to chat.Seat) Message {
	m := Message{
		Type: TypeMsg, Seq: e.Seq, From: "them", At: e.At.UnixMilli(),
		Text: e.Text, Cipher: e.Cipher, IV: e.IV, Ms: e.Ms, Re: e.Re,
	}
	if e.From == to {
		m.From, m.ID = "me", e.ID
	}
	for s, rc := range e.Reacts {
		if rc.Cipher != "" {
			m.Reacts = append(m.Reacts, React{From: side(chat.Seat(s), to), Cipher: rc.Cipher, IV: rc.IV})
		}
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
	m.Type, m.Room, m.Country, m.Key, m.Seq = TypeRoom, r.id, partner.country, partner.key, r.log.Last()
	m.Wide, m.Lang = r.seats[i].wide, string(r.lang)
	m.Offer, m.Contact, m.After = string(r.offer.For(i)), r.contact, r.offer.After()
	m.PeerPhoto = r.bothPhotos()
	if partner.conn == nil && partner.quiet.IsZero() {
		m.Until = partner.until.UnixMilli()
	}
	r.send(i, m)
	r.sendGame(i, time.Now(), true)
	r.sendCall(i, time.Now(), true)
}
