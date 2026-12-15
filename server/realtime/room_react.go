package realtime

import (
	"time"

	"app/domain/chat"
	"app/domain/level"
)

// react sets or takes back a reaction to a remembered message. It isn't a
// turn: a reaction is too easy to send to count as talking.
func (r *room) react(from chat.Seat, m Message, now time.Time) {
	refuse := func(reason string) {
		r.send(from, Message{Type: TypeError, Reason: reason, Seq: m.Seq})
	}
	switch {
	case !r.turns.Level().Allows(level.Reactions) || !r.keysReady() || m.Text != "" || !chat.ValidReact(m.Cipher, m.IV):
		refuse(ErrInvalid)
		return
	case !r.seats[from].limit.Allow(now):
		refuse(ErrSlowDown)
		return
	}
	if m.Seq < 0 {
		if !r.reactAnswer(m.Seq, from, chat.Reaction{Cipher: m.Cipher, IV: m.IV}) {
			refuse(ErrInvalid)
			return
		}
	} else if _, ok := r.log.React(m.Seq, from, chat.Reaction{Cipher: m.Cipher, IV: m.IV}); !ok {
		refuse(ErrInvalid)
		return
	} else {
		r.keepReact(from, m.Seq, chat.Reaction{Cipher: m.Cipher, IV: m.IV})
	}

	for _, to := range []chat.Seat{from, from.Other()} {
		r.send(to, Message{Type: TypeReacted, Seq: m.Seq, From: side(from, to), Cipher: m.Cipher, IV: m.IV})
	}
}

// resume resends what the phone missed: the messages after its last one,
// with their reactions, and the reactions on the ones it already has.
func (r *room) resume(to chat.Seat, after int) {
	for _, e := range r.log.Before(after) {
		for s, rc := range e.Reacts {
			if rc.Cipher != "" {
				r.send(to, Message{Type: TypeReacted, Seq: e.Seq, From: side(chat.Seat(s), to), Cipher: rc.Cipher, IV: rc.IV})
			}
		}
	}
	for _, e := range r.log.After(after) {
		r.send(to, r.message(e, to))
	}
	r.sendAnswerReacts(to)
}

// side is "me" when seat is the one being told, else "them".
func side(seat, to chat.Seat) string {
	if seat == to {
		return "me"
	}

	return "them"
}
