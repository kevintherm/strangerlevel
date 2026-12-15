package realtime

import (
	"app/domain/chat"
	"app/domain/game"
)

// talkFrom runs a move in a Ngobrol game. Typed answers and lines arrive
// sealed by the phone: the room checks their size and passes them on.
func (r *room) talkFrom(from chat.Seat, m Message) bool {
	t := r.play.talk
	sealed := game.Sealed{Cipher: m.Cipher, IV: m.IV}
	if r.contactOnly {
		sealed = game.Sealed{Cipher: m.Text}
	}
	switch m.Act {
	case "answer":
		return r.fitsTalk(sealed, game.MaxAnswer) && t.Answer(from, sealed)
	case "next":
		return t.Next(from, r.lastSeq())
	case "choose":
		return t.Choose(from, m.Opt)
	case "rate":
		return t.Rate(from, m.Opt)
	case "write":
		return r.fitsTalk(sealed, game.MaxLines) && t.Write(from, sealed, m.Opt)
	case "lie":
		return t.GuessLie(from, m.Opt)
	case "swap":
		return t.Swap(from, r.lastSeq())
	case "stop":
		return t.Stop()
	}

	return false
}

// fitsTalk checks sealed text (or plaintext in a contact chat) fits max bytes.
func (r *room) fitsTalk(s game.Sealed, max int) bool {
	if r.contactOnly {
		return len(s.Cipher) > 0 && len(s.Cipher) <= max
	}
	n, ok := chat.ValidCipher(s.Cipher, s.IV)
	return ok && n <= max
}

func (r *room) allocRef() int {
	r.play.lastRef--
	return r.play.lastRef
}

func (r *room) validReply(re int) bool {
	return chat.ValidReply(re, r.log.Last()) || (re < 0 && re >= r.play.lastRef)
}

func (r *room) reactAnswer(ref int, from chat.Seat, rc chat.Reaction) bool {
	if ref >= 0 || ref < r.play.lastRef {
		return false
	}
	if r.play.ansReacts == nil {
		r.play.ansReacts = map[int][2]chat.Reaction{}
	}
	pair := r.play.ansReacts[ref]
	pair[from] = rc
	r.play.ansReacts[ref] = pair

	return true
}

func (r *room) sendAnswerReacts(to chat.Seat) {
	for ref, pair := range r.play.ansReacts {
		for s, rc := range pair {
			if rc.Cipher != "" {
				r.send(to, Message{Type: TypeReacted, Seq: ref, From: side(chat.Seat(s), to), Cipher: rc.Cipher, IV: rc.IV})
			}
		}
	}
}
