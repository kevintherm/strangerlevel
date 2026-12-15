package game

import (
	"time"

	"app/domain/chat"
)

const (
	ChainLives = 3
	MinWordLen = 3
	MaxWordLen = 20
	MaxChain   = 80 // a chain this long ends the game: most lives, then most words
)

// starters are letters many words begin with, to open a chain on.
const starters = "abdkmpst"

type chainState struct {
	turn   chat.Seat
	letter rune
	words  []Played
	used   map[string]bool
	lives  [2]int
}

// Played is one word in the chain.
type Played struct {
	Word   string
	From   chat.Seat
	Reacts [2]chat.Reaction
}

// WordResult is what a Word Chain word did.
type WordResult string

const (
	WordOK      WordResult = ""
	WordInvalid WordResult = "invalid" // not your turn, not playing, or not a word at all
	WordLetter  WordResult = "letter"  // doesn't start with the letter
	WordShort   WordResult = "short"   // under MinWordLen letters
	WordUsed    WordResult = "used"    // already in the chain
	WordUnknown WordResult = "unknown" // not in the word list
)

// TurnTime is how long a turn lasts once the chain has n words: 10 seconds,
// down to 5 as it grows, so every game ends.
func TurnTime(n int) time.Duration {
	return time.Duration(max(5, 10-n/6)) * time.Second
}

// Turn is whose turn it is in Word Chain.
func (m *Match) Turn() chat.Seat { return m.chain.turn }

// Letter is the letter the next word must start with.
func (m *Match) Letter() rune { return m.chain.letter }

// Chain is every word so far, oldest first.
func (m *Match) Chain() []Played { return m.chain.words }

// Lives is how many lives seat s has left.
func (m *Match) Lives(s chat.Seat) int { return m.chain.lives[s] }

// ReactWord sets from's encrypted reaction on word idx (must be the other's word).
func (m *Match) ReactWord(from chat.Seat, idx int, r chat.Reaction) bool {
	if m.Kind != Chain || m.Phase != Playing || idx < 0 || idx >= len(m.chain.words) || m.chain.words[idx].From == from {
		return false
	}
	m.chain.words[idx].Reacts[from] = r

	return true
}

// Play is a word from seat from.
func (m *Match) Play(from chat.Seat, text string, now time.Time) WordResult {
	w := Normalize(text)
	if m.Kind != Chain || m.Phase != Playing || from != m.chain.turn || w == "" || len(w) > MaxWordLen {
		return WordInvalid
	}
	switch {
	case []rune(w)[0] != m.chain.letter:
		return WordLetter
	case len([]rune(w)) < MinWordLen:
		return WordShort
	case m.chain.used[w]:
		return WordUsed
	case !KnownIn(m.Lang, w):
		return WordUnknown
	}

	m.chain.used[w] = true
	m.chain.words = append(m.chain.words, Played{Word: w, From: from})
	m.Points[from]++
	r := []rune(w)
	m.chain.letter, m.chain.turn = r[len(r)-1], from.Other()
	if len(m.chain.words) >= MaxChain {
		m.endChain()
		return WordOK
	}
	m.Until = now.Add(TurnTime(len(m.chain.words)))

	return WordOK
}

func (m *Match) startChain(now time.Time) {
	m.chain = chainState{
		turn:   m.first,
		letter: rune(starters[m.pick(len(starters))]),
		used:   map[string]bool{},
		lives:  [2]int{ChainLives, ChainLives},
	}
	m.Phase, m.Until = Playing, now.Add(TurnTime(0))
}

// chainTimeout costs the one whose turn ran out a life, and passes the same
// letter to the other.
func (m *Match) chainTimeout(now time.Time) {
	t := m.chain.turn
	m.chain.lives[t]--
	if m.chain.lives[t] == 0 {
		m.Winner = int(t.Other())
		m.finish()
		return
	}
	m.chain.turn = t.Other()
	m.Until = now.Add(TurnTime(len(m.chain.words)))
}

func (m *Match) endChain() {
	switch a, b := m.chain.lives[0], m.chain.lives[1]; {
	case a > b:
		m.Winner = 0
	case b > a:
		m.Winner = 1
	}
	m.finish()
}
