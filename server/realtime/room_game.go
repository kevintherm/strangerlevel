package realtime

import (
	"math/rand/v2"
	"time"

	"app/domain/chat"
	"app/domain/game"
	"app/domain/level"
	"app/domain/stats"
)

// play is the room's Lv 3 games: an open ask, the match, and the score
// between the two, which outlives each match.
type play struct {
	asked     bool
	kind      game.Kind
	from      chat.Seat // who asked
	match     *game.Match
	talk      *game.Talk // a Ngobrol game; only one of match and talk at a time
	record    game.Record
	ink       inkLog
	hinted    bool // the guesser was sent the half-time hint
	counted   bool // the match's winner is in the record
	lastRef   int  // negative refs for revealed Ngobrol answers (-1, -2, …)
	ansReacts map[int][2]chat.Reaction
	timer     *time.Timer
}

// gameFrom runs a game act from seat from.
func (r *room) gameFrom(from chat.Seat, m Message, now time.Time) {
	p := &r.play
	busy := p.match != nil && p.match.Phase != game.Over
	talking := p.talk != nil && !p.talk.Over
	ok := r.turns.Level().Allows(level.Games)
	switch m.Act {
	case "invite":
		kind := game.Kind(m.Game)
		if ok = ok && kind.Valid() && !busy && !talking; !ok {
			break
		}
		if p.asked && p.from != from && p.kind == kind {
			r.startGame(kind, p.from, now)
			break
		}
		p.asked, p.kind, p.from = true, kind, from
	case "yes":
		if ok = p.asked && p.from != from; ok {
			r.startGame(p.kind, p.from, now)
		}
	case "no", "cancel":
		if ok = p.asked && (p.from == from) == (m.Act == "cancel"); ok {
			p.asked = false
		}
	case "quit":
		if ok = busy && p.match.Quit(from); ok {
			r.gameOver()
		}
	case "rematch":
		if ok = p.match != nil && p.match.Phase == game.Over; ok && p.match.WantRematch(from) {
			r.startGame(p.match.Kind, p.match.First().Other(), now)
		}
	case "guess":
		// Everything the guesser types is a guess. Their phone posts one
		// that missed as a chat message, so the guesser can talk too.
		res := game.GuessInvalid
		if busy {
			res = p.match.Guess(from, m.Text, now)
		}
		r.send(from, Message{Type: TypeGame, Reason: guessReason(res), Play: r.gameView(from, now)})
		if res == game.GuessInvalid {
			return
		}
	case "word":
		if !busy {
			ok = false
			break
		}
		if res := p.match.PlayWord(from, m.Text, now); res != game.WordOK {
			r.send(from, Message{Type: TypeGame, Reason: string(res), Play: r.gameView(from, now)})
			return
		}
	case "pick":
		ok = busy && p.match.QuizPick(from, m.Opt, now)
	case "drop":
		ok = busy && p.match.Drop(from, m.Opt, now)
	case "react":
		if r.contactOnly {
			ok = busy && (m.Text == "" || chat.ValidEmoji(m.Text)) && r.seats[from].limit.Allow(now) && p.match.ReactWord(from, m.Opt, chat.Reaction{Cipher: m.Text})
			break
		}
		ok = busy && r.keysReady() && m.Text == "" && chat.ValidReact(m.Cipher, m.IV) &&
			r.seats[from].limit.Allow(now) && p.match.ReactWord(from, m.Opt, chat.Reaction{Cipher: m.Cipher, IV: m.IV})
	default:
		ok = talking && r.talkFrom(from, m)
	}
	if !ok {
		r.send(from, Message{Type: TypeError, Reason: ErrInvalid})
		return
	}
	if p.match != nil && p.match.Phase == game.Over && m.Act != "rematch" && m.Act != "invite" {
		r.gameOver()
	}
	r.gameChanged(now)
}

func (r *room) startGame(kind game.Kind, first chat.Seat, now time.Time) {
	r.play.asked = false
	r.hub.count.Add(stats.Game(string(kind)), 1)
	if kind.Talk() {
		t := game.StartTalk(kind, first, r.lastSeq(), rand.IntN)
		t.UseRef(r.allocRef)
		r.play.match, r.play.talk = nil, t
		return
	}
	r.play.talk = nil
	r.play.match = game.Start(kind, first, now, rand.IntN)
	r.play.ink, r.play.hinted, r.play.counted = inkLog{}, false, false
}

// gameOver counts a finished match in the score, once.
func (r *room) gameOver() {
	if m := r.play.match; m != nil && !r.play.counted {
		r.play.record.Add(m.Kind, m.Winner)
		r.play.counted = true
	}
}

// tickGame moves the match on when its phase runs out, and sends the
// guesser the first letter at half time.
func (r *room) tickGame(now time.Time) {
	m := r.play.match
	if m == nil {
		return
	}
	round := m.Round()
	if m.Tick(now) {
		if m.Round() != round || m.Phase == game.Versus {
			r.play.ink, r.play.hinted = inkLog{}, false
		}
		if m.Phase == game.Over {
			r.gameOver()
		}
		r.gameChanged(now)
		return
	}
	if m.Kind == game.Doodle && m.Phase == game.Playing && !r.play.hinted && !now.Before(m.HintAt()) {
		r.play.hinted = true
		r.gameChanged(now)
		return
	}
	r.scheduleGame(now)
}

// gameChanged tells both people where the game stands and sets the timer.
func (r *room) gameChanged(now time.Time) {
	for i := range r.seats {
		r.sendGame(chat.Seat(i), now, false)
	}
	r.scheduleGame(now)
}

func (r *room) scheduleGame(now time.Time) {
	p := &r.play
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	m := p.match
	if m == nil || m.Until.IsZero() {
		return
	}
	next := m.Until
	if m.Kind == game.Doodle && m.Phase == game.Playing && !p.hinted && m.HintAt().Before(next) {
		next = m.HintAt()
	}
	p.timer = time.NewTimer(max(0, next.Sub(now)))
}

// sendGame sends seat to the game; on reconnect (again) only when there is
// one, with the drawing so far.
func (r *room) sendGame(to chat.Seat, now time.Time, again bool) {
	p := &r.play
	if again && !p.asked && p.match == nil && p.talk == nil {
		return
	}
	r.send(to, Message{Type: TypeGame, Play: r.gameView(to, now)})
	if again && len(p.ink.strokes) > 0 {
		r.send(to, Message{Type: TypeInk, Inks: p.ink.strokes})
	}
}

func guessReason(res game.GuessResult) string {
	if res == game.GuessRight {
		return GuessHit
	}

	return GuessMissed
}
