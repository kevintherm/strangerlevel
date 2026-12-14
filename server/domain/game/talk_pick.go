package game

import "app/domain/chat"

// Pair is this round's This or That.
func (t *Talk) Pair() ThisOrPair { return thisOrPairs[t.question] }

// Choose records s's pick (0 or 1) this round. Once both picked, the round
// goes in the list and the next pair comes; after the last, the game ends.
func (t *Talk) Choose(s chat.Seat, opt int) bool {
	if t.Over || t.Kind != ThisOr || t.chose[s] != -1 || opt < 0 || opt > 1 {
		return false
	}
	t.chose[s] = opt
	if t.chose[s.Other()] == -1 {
		return true
	}
	t.alike = append(t.alike, Past{Pair: t.Pair(), Picks: t.chose, Alike: t.chose[0] == t.chose[1], Ref: t.ref()})
	if t.Round == ThisOrRounds {
		t.Over = true
	} else {
		t.begin(t.After) // the card stays where the game began
	}

	return true
}

// Chose is s's pick this round, -1 for none yet.
func (t *Talk) Chose(s chat.Seat) int { return t.chose[s] }

// Rounds are the This or That rounds played so far.
func (t *Talk) Rounds() []Past { return t.alike }

// Alike is how many picks were the same.
func (t *Talk) Alike() int {
	n := 0
	for _, p := range t.alike {
		if p.Alike {
			n++
		}
	}

	return n
}

// Writer is who writes this round of Two Truths and a Lie.
func (t *Talk) Writer() chat.Seat { return t.writer }

// Write takes the writer's three sealed lines and which one is the lie.
func (t *Talk) Write(s chat.Seat, lines Sealed, lie int) bool {
	if t.Over || t.Kind != Truths || s != t.writer || t.lines.set() || !lines.set() || lie < 0 || lie > 2 {
		return false
	}
	t.lines, t.lie = lines, lie

	return true
}

// Lines are this round's sealed lines, once written.
func (t *Talk) Lines() Sealed { return t.lines }

// Lie is which line is the lie, -1 before it's written.
func (t *Talk) Lie() int { return t.lie }

// GuessLie is the other's one tap on the line they think is the lie.
func (t *Talk) GuessLie(s chat.Seat, i int) bool {
	if t.Over || t.Kind != Truths || s == t.writer || !t.lines.set() || t.guess != -1 || i < 0 || i > 2 {
		return false
	}
	t.guess = i
	t.lineRefs = [3]int{t.ref(), t.ref(), t.ref()}

	return true
}

// LineRefs are the negative refs for the three lines once the lie is guessed.
func (t *Talk) LineRefs() [3]int { return t.lineRefs }

// Guessed is the guess, -1 for none yet.
func (t *Talk) Guessed() int { return t.guess }

// Swap is the guesser's "my turn to write": a new round under message after.
func (t *Talk) Swap(s chat.Seat, after int) bool {
	if t.Over || t.Kind != Truths || t.guess == -1 || s == t.writer {
		return false
	}
	t.writer = s
	t.begin(after)

	return true
}

// Thing is this round's Rate It subject.
func (t *Talk) Thing() Line { return rateThings[t.question] }

// Rate records s's rating (1..10) this round. Once both rated, both open
// together and the next thing comes; after RateRounds, the game ends.
func (t *Talk) Rate(s chat.Seat, score int) bool {
	if t.Over || t.Kind != Rate || t.chose[s] != -1 || score < 1 || score > 10 {
		return false
	}
	t.chose[s] = score
	if t.chose[s.Other()] == -1 {
		return true
	}
	t.rated = append(t.rated, Rated{Thing: t.Thing(), Scores: t.chose, Ref: t.ref()})
	if t.Round == RateRounds {
		t.Over = true
	} else {
		t.begin(t.After)
	}

	return true
}

// RatedRounds are the finished Rate It rounds so far.
func (t *Talk) RatedRounds() []Rated { return t.rated }
