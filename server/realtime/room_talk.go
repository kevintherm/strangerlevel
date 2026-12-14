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
	switch m.Act {
	case "answer":
		return fits(sealed, game.MaxAnswer) && t.Answer(from, sealed)
	case "next":
		return t.Next(from, r.log.Last())
	case "choose":
		return t.Choose(from, m.Opt)
	case "write":
		return fits(sealed, game.MaxLines) && t.Write(from, sealed, m.Opt)
	case "lie":
		return t.GuessLie(from, m.Opt)
	case "swap":
		return t.Swap(from, r.log.Last())
	case "stop":
		return t.Stop()
	}

	return false
}

// fits checks sealed text and that it's at most max bytes once opened.
func fits(s game.Sealed, max int) bool {
	n, ok := chat.ValidCipher(s.Cipher, s.IV)
	return ok && n <= max
}
