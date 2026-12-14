package game

import "app/domain/chat"

// Rounds of the Ngobrol games that have an end. Two Truths and a Lie goes
// on, taking turns, until someone stops it.
const (
	SameRounds   = 5
	ThisOrRounds = 5
	RateRounds   = 5
)

// Longest plaintext, in bytes, of a sealed Same Question answer and of the
// three Two Truths lines together.
const (
	MaxAnswer = 300
	MaxLines  = 420
)

// Sealed is text end-to-end encrypted by a phone: the server keeps and
// passes it on, and never reads it.
type Sealed struct {
	Cipher string `json:"cipher"`
	IV     string `json:"iv"`
}

func (s Sealed) set() bool { return s.Cipher != "" }

// Talk is one Ngobrol game. The room owns it, so it needs no locks.
type Talk struct {
	Kind  Kind
	Round int  // from 1
	After int  // the last message when the round began: its card sits under it
	Over  bool // stopped, or the last round is done

	first chat.Seat // who asked
	pick  func(n int) int
	ref   func() int // allocates negative answer refs (-1, -2, …)
	used  map[int]bool

	question   int       // Same Question: index into its round's questions; This or That: into pairs
	answers    [2]Sealed // Same Question
	answerRefs [2]int    // Same Question: negative refs once both answered
	next       [2]bool   // Same Question: wants the next question

	chose [2]int  // This or That (0/1) or Rate It (1..10); -1 for none yet
	alike []Past  // This or That: the rounds before
	rated []Rated // Rate It: the rounds before

	writer   chat.Seat // Two Truths: who writes this round
	lines    Sealed
	lineRefs [3]int // Two Truths: negative refs once the lie is guessed
	lie      int    // which line is the lie
	guess    int    // the other's guess, -1 for none yet
}

// Past is a finished This or That round.
type Past struct {
	Pair  ThisOrPair
	Picks [2]int
	Alike bool
	Ref   int
}

// Rated is a finished Rate It round.
type Rated struct {
	Thing  Line
	Scores [2]int
	Ref    int
}

// StartTalk begins a Ngobrol game of kind k, asked for by first, under
// message after. pick returns a random number in [0, n).
func StartTalk(k Kind, first chat.Seat, after int, pick func(n int) int) *Talk {
	n := 0
	t := &Talk{
		Kind: k, first: first, pick: pick, used: map[int]bool{}, writer: first,
		ref: func() int { n--; return n },
	}
	t.begin(after)

	return t
}

// UseRef sets the allocator for negative answer refs, shared across games in a room.
func (t *Talk) UseRef(fn func() int) {
	if fn != nil {
		t.ref = fn
	}
}

// begin opens the next round under message after.
func (t *Talk) begin(after int) {
	t.Round++
	t.After = after
	t.answers, t.answerRefs, t.next, t.chose = [2]Sealed{}, [2]int{}, [2]bool{}, [2]int{-1, -1}
	t.lines, t.lineRefs, t.lie, t.guess = Sealed{}, [3]int{}, -1, -1
	switch t.Kind {
	case Same:
		t.question = t.fresh(len(sameQuestions[t.Round-1]), t.Round*100)
	case ThisOr:
		t.question = t.fresh(len(thisOrPairs), 0)
	case Rate:
		t.question = t.fresh(len(rateThings), 900)
	}
}

// fresh picks one of n not picked before in this game; base keeps the
// rounds' lists apart.
func (t *Talk) fresh(n, base int) int {
	for range 8 {
		if i := t.pick(n); !t.used[base+i] {
			t.used[base+i] = true
			return i
		}
	}

	return t.pick(n)
}

// Stop ends the game ("Udahan").
func (t *Talk) Stop() bool {
	if t.Over {
		return false
	}
	t.Over = true

	return true
}

// Question is this round's Same Question.
func (t *Talk) Question() Line { return sameQuestions[t.Round-1][t.question] }

// Answer seals s's answer to this round's question; once given it can't change.
func (t *Talk) Answer(s chat.Seat, a Sealed) bool {
	if t.Over || t.Kind != Same || t.answers[s].set() || !a.set() {
		return false
	}
	t.answers[s] = a
	if t.Revealed() {
		t.answerRefs = [2]int{t.ref(), t.ref()}
	}

	return true
}

// Answers are both answers, shown only once both are in.
func (t *Talk) Answers() [2]Sealed { return t.answers }

// AnswerRefs are the negative refs for both answers once revealed.
func (t *Talk) AnswerRefs() [2]int { return t.answerRefs }

// Answered reports whether s answered this round.
func (t *Talk) Answered(s chat.Seat) bool { return t.answers[s].set() }

// Revealed reports whether both answered this round.
func (t *Talk) Revealed() bool { return t.answers[0].set() && t.answers[1].set() }

// Next records that s wants the next question; once both do, it opens under
// message after. After the last round, it ends the game.
func (t *Talk) Next(s chat.Seat, after int) bool {
	if t.Over || t.Kind != Same || !t.Revealed() || t.next[s] {
		return false
	}
	t.next[s] = true
	if !t.next[s.Other()] {
		return true
	}
	if t.Round == SameRounds {
		t.Over = true
	} else {
		t.begin(after)
	}

	return true
}

// WantsNext reports whether s asked for the next question.
func (t *Talk) WantsNext(s chat.Seat) bool { return t.next[s] }
