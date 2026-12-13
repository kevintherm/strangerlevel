package realtime

import (
	"time"

	"app/domain/chat"
	"app/domain/level"
	"app/domain/stats"
)

// voice relays an encrypted voice note. They unlock at Lv 2, which a chat
// only reaches well past chat.Plain, so a voice note is always encrypted.
func (r *room) voice(from chat.Seat, m Message, now time.Time) {
	refuse := func(reason string) {
		r.send(from, Message{Type: TypeError, Reason: reason, ID: m.ID})
	}
	if e, ok := r.log.Find(from, m.ID); ok {
		r.send(from, r.message(e, from)) // a resend: confirm it again
		return
	}
	switch {
	case m.ID == "" || len(m.ID) > 64 || m.Text != "" || !chat.ValidReply(m.Re, r.log.Last()):
		refuse(ErrInvalid)
	case !r.turns.Level().Allows(level.Voice) || !r.keysReady():
		refuse(ErrInvalid)
	case !chat.ValidVoice(m.Cipher, m.IV, m.Ms):
		refuse(ErrInvalid)
	case !r.seats[from].limit.Allow(now):
		refuse(ErrSlowDown)
	default:
		before := r.turns.Count()
		e, _ := r.log.AddVoice(from, m.ID, m.Cipher, m.IV, m.Ms, now)
		// A voice note counts like a message with something in it.
		counted := r.turns.RecordLength(from, chat.MinTurnLength, now)
		r.deliver(r.log.Quote(e.Seq, m.Re), counted, before)
		r.hub.count.Add(stats.VoiceNotes, 1)
	}
}
