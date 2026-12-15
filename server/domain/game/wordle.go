package game

import (
	"time"

	"app/domain/chat"
)

const (
	WordleLen   = 5
	WordleTries = 6
	WordleTime  = 90 * time.Second
	WordlePause = 2200 * time.Millisecond
)

// WordleGuess is one 5-letter guess and its 5-char mark string:
// 'g' exact, 'y' wrong spot, 'x' absent.
type WordleGuess struct {
	Word  string
	Marks string
}

type wordleState struct {
	secret string
	tries  [2][]WordleGuess
	best   [2]int // best score (2*green + yellow) for tie-break if neither solves
}

// WordleSecret is the round's target word (only shown to clients in Pause/Over).
func (m *Match) WordleSecret() string { return m.wordle.secret }

// WordleMine returns seat to's guesses with letters and marks.
func (m *Match) WordleMine(to chat.Seat) []WordleGuess { return m.wordle.tries[to] }

// WordleTheirMarks returns only the opponent's mark strings — never their letters.
func (m *Match) WordleTheirMarks(to chat.Seat) []string {
	src := m.wordle.tries[to.Other()]
	if len(src) == 0 {
		return nil
	}
	out := make([]string, len(src))
	for i, g := range src {
		out[i] = g.Marks
	}

	return out
}

// PlayWord routes a word submission to Word Chain or Wordle Duel.
func (m *Match) PlayWord(from chat.Seat, text string, now time.Time) WordResult {
	if m.Kind == Wordle {
		return m.WordleGuess(from, text, now)
	}

	return m.Play(from, text, now)
}

// WordleGuess checks a 5-letter Indonesian guess from seat from.
func (m *Match) WordleGuess(from chat.Seat, text string, now time.Time) WordResult {
	w := Normalize(text)
	if m.Kind != Wordle || m.Phase != Playing || len(m.wordle.tries[from]) >= WordleTries {
		return WordInvalid
	}
	if len([]rune(w)) != WordleLen {
		return WordShort
	}
	if !KnownIn(m.Lang, w) {
		return WordUnknown
	}

	marks, score := scoreWordle(m.wordle.secret, w)
	m.wordle.tries[from] = append(m.wordle.tries[from], WordleGuess{Word: w, Marks: marks})
	if score > m.wordle.best[from] {
		m.wordle.best[from] = score
	}
	if w == m.wordle.secret {
		m.Winner = int(from)
		m.Points[from] = (WordleTries + 1 - len(m.wordle.tries[from])) * 10
		m.Phase, m.Until = Pause, now.Add(WordlePause)
		return WordOK
	}
	if len(m.wordle.tries[0]) >= WordleTries && len(m.wordle.tries[1]) >= WordleTries {
		m.endWordle(now)
	}

	return WordOK
}

func (m *Match) startWordle(now time.Time) {
	answers := wordleAnswersFor(m.Lang)
	m.wordle = wordleState{secret: answers[m.pick(len(answers))]}
	m.Phase, m.Until = Playing, now.Add(WordleTime)
}

func (m *Match) endWordle(now time.Time) {
	switch a, b := m.wordle.best[0], m.wordle.best[1]; {
	case a > b:
		m.Winner = 0
	case b > a:
		m.Winner = 1
	default:
		m.Winner = Tie
	}
	m.Phase, m.Until = Pause, now.Add(WordlePause)
}

// scoreWordle scores guess against secret using standard Wordle duplicate rules:
// exact ('g') matches consume letters first, then present ('y') matches.
func scoreWordle(secret, guess string) (string, int) {
	var (
		out   [WordleLen]byte
		left  [26]int
		score int
	)
	for i := range WordleLen {
		if guess[i] == secret[i] {
			out[i] = 'g'
			score += 2
		} else {
			out[i] = 'x'
			if c := secret[i]; c >= 'a' && c <= 'z' {
				left[c-'a']++
			}
		}
	}
	for i := range WordleLen {
		if out[i] == 'g' {
			continue
		}
		if c := guess[i]; c >= 'a' && c <= 'z' && left[c-'a'] > 0 {
			out[i] = 'y'
			left[c-'a']--
			score++
		}
	}

	return string(out[:]), score
}
