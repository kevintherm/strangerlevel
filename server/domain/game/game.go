// Package game holds the rules of the Lv 3 games: Doodle Duel and Word
// Chain. A Match is one game between the two seats of a room. Like the rest
// of domain/, it knows nothing of sockets: the room calls it with the time.
package game

import (
	"time"

	"app/domain/chat"
)

// Kind is which game.
type Kind string

const (
	Doodle Kind = "doodle" // one draws, the other guesses
	Chain  Kind = "chain"  // Indonesian word chain
	Quiz   Kind = "quiz"   // 7 general-knowledge questions, faster scores more
	Four   Kind = "four"   // 7×6 connect four
	Wordle Kind = "wordle" // 5-letter Indonesian word race, 6 guesses
	Same   Kind = "same"   // Ngobrol: one question, both answer
	ThisOr Kind = "thisor" // Ngobrol: quick picks between two things
	Truths Kind = "truths" // Ngobrol: two truths and a lie
	Rate   Kind = "rate"   // Ngobrol: rate a thing 1 to 10
)

// Valid reports whether k is a game the app has.
func (k Kind) Valid() bool {
	return k == Doodle || k == Chain || k == Quiz || k == Four || k == Wordle || k.Talk()
}

// Talk reports whether k is a Ngobrol game: played on a card in the chat,
// with no clock and no winner.
func (k Kind) Talk() bool { return k == Same || k == ThisOr || k == Truths || k == Rate }

// Phase is where a match stands.
type Phase string

const (
	Versus  Phase = "versus" // who plays whom, then 3, 2, 1
	Playing Phase = "play"
	Pause   Phase = "pause" // Doodle Duel: between rounds, the word shown
	Over    Phase = "over"
)

// CountIn is how long the versus screen stays before the game starts.
const CountIn = 3 * time.Second

// Winner values besides a seat.
const (
	Undecided = -1
	Tie       = 2
)

// Match is one game. The room owns it, so it needs no locks.
type Match struct {
	Kind    Kind
	Lang    Lang
	Phase   Phase
	Until   time.Time // when the phase ends; zero once it's over
	Points  [2]int
	Winner  int // a seat, Tie, or Undecided
	Rematch [2]bool

	first  chat.Seat // who goes first: the one who asked
	pick   func(n int) int
	doodle doodle
	chain  chainState
	quiz   quizState
	four   fourState
	wordle wordleState
}

// Start begins a match of kind k in Indonesian; StartLang picks the word language.
func Start(k Kind, first chat.Seat, now time.Time, pick func(n int) int) *Match {
	return StartLang(k, first, LangID, now, pick)
}

// StartLang begins a match of kind k using lang's word lists.
func StartLang(k Kind, first chat.Seat, lang Lang, now time.Time, pick func(n int) int) *Match {
	return &Match{Kind: k, Lang: ParseLang(string(lang)), Phase: Versus, Until: now.Add(CountIn), Winner: Undecided, first: first, pick: pick}
}

// Tick moves the match on once its phase has run out, and reports whether
// anything changed.
func (m *Match) Tick(now time.Time) bool {
	if m.Until.IsZero() || now.Before(m.Until) {
		return false
	}
	switch {
	case m.Phase == Versus && m.Kind == Doodle:
		m.startRound(now)
	case m.Phase == Versus && m.Kind == Quiz:
		m.startQuiz(now)
	case m.Phase == Versus && m.Kind == Four:
		m.startFour(now)
	case m.Phase == Versus && m.Kind == Wordle:
		m.startWordle(now)
	case m.Phase == Versus:
		m.startChain(now)
	case m.Phase == Playing && m.Kind == Doodle:
		m.Phase, m.Until = Pause, now.Add(Between)
	case m.Phase == Playing && m.Kind == Quiz:
		m.Phase, m.Until = Pause, now.Add(QuizBetween)
	case m.Phase == Playing && m.Kind == Four:
		m.fourTimeout()
	case m.Phase == Playing && m.Kind == Wordle:
		m.endWordle(now)
	case m.Phase == Playing:
		m.chainTimeout(now)
	case m.Phase == Pause && m.Kind == Quiz:
		m.nextQuizRound(now)
	case m.Phase == Pause && (m.Kind == Four || m.Kind == Wordle):
		m.finish()
	case m.Phase == Pause:
		m.nextRound(now)
	}

	return true
}

// Quit ends the match early; the one who quit loses.
func (m *Match) Quit(from chat.Seat) bool {
	if m.Phase == Over {
		return false
	}
	m.Winner = int(from.Other())
	m.finish()

	return true
}

// WantRematch records that from wants to play again, and reports whether
// both do now.
func (m *Match) WantRematch(from chat.Seat) bool {
	if m.Phase != Over {
		return false
	}
	m.Rematch[from] = true

	return m.Rematch[0] && m.Rematch[1]
}

// First is who asked for the match.
func (m *Match) First() chat.Seat { return m.first }

// finish ends the match. A winner set before (a quit, lives run out)
// stands; otherwise the points decide.
func (m *Match) finish() {
	m.Phase, m.Until = Over, time.Time{}
	if m.Winner != Undecided {
		return
	}
	switch {
	case m.Points[0] > m.Points[1]:
		m.Winner = 0
	case m.Points[1] > m.Points[0]:
		m.Winner = 1
	default:
		m.Winner = Tie
	}
}
