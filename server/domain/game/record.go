package game

import "app/domain/chat"

// Record is how two people have done against each other in one chat: wins
// each ("Skor kalian 3 – 2"), and the current winning streak.
type Record struct {
	Wins   [2]int
	Streak int       // games in a row won by Holder
	Holder chat.Seat // who holds the streak
}

// Add counts a finished match's winner: a seat, or Tie.
func (r *Record) Add(winner int) {
	if winner != 0 && winner != 1 {
		r.Streak = 0
		return
	}
	w := chat.Seat(winner)
	r.Wins[w]++
	if r.Streak > 0 && r.Holder == w {
		r.Streak++
		return
	}
	r.Holder, r.Streak = w, 1
}

// StreakOf is s's winning streak, or 0 when the other holds it.
func (r Record) StreakOf(s chat.Seat) int {
	if r.Holder != s {
		return 0
	}

	return r.Streak
}
