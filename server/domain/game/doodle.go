package game

import (
	"strings"
	"time"

	"app/domain/chat"
)

const (
	DoodleRounds = 4 // each draws twice
	DrawTime     = 60 * time.Second
	Between      = 4 * time.Second // the word stays on screen between rounds
	MaxGuesses   = 30              // per round
	MaxGuessLen  = 40
	guessBase    = 20 // points for a right guess, plus a point per second left
)

type doodle struct {
	round   int
	word    Word
	used    map[int]bool
	guesses []Guess
	solved  bool
	began   time.Time
}

// Guess is one try at the word, as the drawer sees it.
type Guess struct {
	Text  string
	Close bool // nearly right
}

// GuessResult is what a guess did.
type GuessResult int

const (
	GuessInvalid GuessResult = iota
	GuessWrong
	GuessRight
)

// Round is the Doodle Duel round, from 1.
func (m *Match) Round() int { return m.doodle.round + 1 }

// Drawer is who draws this round. They take turns, the one who asked first.
func (m *Match) Drawer() chat.Seat { return (m.first + chat.Seat(m.doodle.round)) % 2 }

// Word is this round's word. Only the drawer may see it while they draw.
func (m *Match) Word() Word { return m.doodle.word }

// Solved reports whether this round's word was guessed.
func (m *Match) Solved() bool { return m.doodle.solved }

// Guesses are this round's wrong guesses so far.
func (m *Match) Guesses() []Guess { return m.doodle.guesses }

// Hint is the word with its letters hidden, as "_" per letter, in each
// language; past half time, the first letter shows.
func (m *Match) Hint(now time.Time) (id, en string) {
	first := !now.Before(m.doodle.began.Add(DrawTime / 2))
	return mask(m.doodle.word.ID, first), mask(m.doodle.word.EN, first)
}

// HintAt is when the hint shows the first letter.
func (m *Match) HintAt() time.Time { return m.doodle.began.Add(DrawTime / 2) }

// Guess is the guesser's try at the word.
func (m *Match) Guess(from chat.Seat, text string, now time.Time) GuessResult {
	g := Normalize(text)
	if m.Kind != Doodle || m.Phase != Playing || from == m.Drawer() || g == "" ||
		len([]rune(text)) > MaxGuessLen || len(m.doodle.guesses) >= MaxGuesses {
		return GuessInvalid
	}
	if m.doodle.word.Is(g) {
		left := int(m.Until.Sub(now) / time.Second)
		m.Points[from] += guessBase + left
		m.Points[from.Other()] += (guessBase + left) / 2
		m.doodle.solved = true
		m.Phase, m.Until = Pause, now.Add(Between)
		return GuessRight
	}
	m.doodle.guesses = append(m.doodle.guesses, Guess{Text: g, Close: m.doodle.word.Near(g)})

	return GuessWrong
}

func (m *Match) startRound(now time.Time) {
	if m.doodle.used == nil {
		m.doodle.used = map[int]bool{}
	}
	i := m.pick(len(Words))
	for m.doodle.used[i] {
		i = (i + 1) % len(Words)
	}
	m.doodle.used[i] = true
	m.doodle.word, m.doodle.guesses, m.doodle.solved, m.doodle.began = Words[i], nil, false, now
	m.Phase, m.Until = Playing, now.Add(DrawTime)
}

func (m *Match) nextRound(now time.Time) {
	if m.doodle.round+1 >= DoodleRounds {
		m.finish()
		return
	}
	m.doodle.round++
	m.startRound(now)
}

func mask(word string, first bool) string {
	var b strings.Builder
	for i, r := range []rune(word) {
		switch {
		case r == ' ':
			b.WriteRune(' ')
		case i == 0 && first:
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}

	return b.String()
}
