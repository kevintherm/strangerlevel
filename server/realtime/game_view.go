package realtime

import (
	"time"

	"app/domain/chat"
	"app/domain/game"
)

// GameView is a Lv 3 game as one person sees it. The word to draw is only
// in the drawer's view until the round ends.
type GameView struct {
	Kind    string          `json:"kind,omitempty"`
	Lang    string          `json:"lang,omitempty"`
	Phase   string          `json:"phase"`          // asked, versus, play, pause, over, talk (Ngobrol); none when nothing is open
	By      string          `json:"by,omitempty"`   // asked: who asked, "me" or "them"
	Left    int             `json:"left,omitempty"` // ms until the phase ends
	Points  Pair            `json:"points"`
	Wins    Pair            `json:"wins"`             // "Skor kalian": games won in this chat
	Each    map[string]Pair `json:"each,omitempty"`   // the same, for each game
	Streak  int             `json:"streak,omitempty"` // your winning streak
	Result  string          `json:"result,omitempty"` // over: win, lose or tie
	Rematch Pair            `json:"rematch"`          // 1 when that side asked for a rematch
	Round   int             `json:"round,omitempty"`  // Doodle Duel, from 1
	Rounds  int             `json:"rounds,omitempty"`
	Draw    bool            `json:"draw,omitempty"`    // Doodle Duel: you draw this round
	Word    *WordView       `json:"word,omitempty"`    // the drawer's word; both see it in a pause
	Hint    *WordView       `json:"hint,omitempty"`    // the guesser's: "_" per hidden letter
	Guesses []GuessView     `json:"guesses,omitempty"` // this round's wrong guesses
	Solved  bool            `json:"solved,omitempty"`
	Words   []ChainWord     `json:"words,omitempty"`  // Word Chain, oldest first
	Letter  string          `json:"letter,omitempty"` // the next word starts with it
	Turn    bool            `json:"turn,omitempty"`   // Word Chain: yours
	Lives   Pair            `json:"lives"`
	Quiz    *QuizView       `json:"quiz,omitempty"`   // Quiz Duel
	Four    *FourView       `json:"four,omitempty"`   // Four in a Row
	Wordle  *WordleView     `json:"wordle,omitempty"` // Wordle Duel
	Talk    *TalkView       `json:"talk,omitempty"`   // a Ngobrol game (talk_view.go)
}

// FourView is the 7×6 Four in a Row board as a seat sees it.
type FourView struct {
	Board string `json:"board"` // 42 chars: '0' empty, '1' mine, '2' theirs
	Moves int    `json:"moves"`
	Last  int    `json:"last"`          // last column dropped, or -1
	Win   []int  `json:"win,omitempty"` // winning 4-in-a-row cell indices during pause
}

// WordleView is Wordle Duel as a seat sees it: own words+marks, opponent marks only.
type WordleView struct {
	Mine   []WordleRow `json:"mine,omitempty"`
	Theirs []string    `json:"theirs,omitempty"`
	Answer string      `json:"answer,omitempty"` // revealed during pause/over
}

type WordleRow struct {
	Word  string `json:"w"`
	Marks string `json:"m"`
}
type QuizView struct {
	Cat     WordView   `json:"cat"`
	Q       WordView   `json:"q"`
	Options []WordView `json:"options"`
	Choice  int        `json:"choice"`         // 0..3, or -1
	Them    bool       `json:"them,omitempty"` // partner already answered
	Answer  int        `json:"answer"`         // 0..3 during pause, else -1
}

// Pair is a number for each side.
type Pair struct {
	Me   int `json:"me"`
	Them int `json:"them"`
}

type WordView struct {
	ID string `json:"id"`
	EN string `json:"en"`
}

type GuessView struct {
	Text  string `json:"text"`
	Close bool   `json:"close,omitempty"`
}

type ChainWord struct {
	Word   string  `json:"w"`
	Me     bool    `json:"me,omitempty"`
	Reacts []React `json:"reacts,omitempty"`
}

// Ink is a piece of a drawing: points of stroke S, or taking S back, or
// clearing the canvas. Points are x, y pairs on a 0–1000 square.
type Ink struct {
	S     int   `json:"s"`
	C     int   `json:"c,omitempty"` // colour, 0–3
	W     int   `json:"w,omitempty"` // width, 0–2
	P     []int `json:"p,omitempty"`
	Undo  bool  `json:"undo,omitempty"`
	Clear bool  `json:"clear,omitempty"`
}

func pairOf(v [2]int, to chat.Seat) Pair { return Pair{Me: v[to], Them: v[to.Other()]} }

func flag(b bool) int {
	if b {
		return 1
	}

	return 0
}

// gameView is the room's game as the person in seat to sees it.
func (r *room) gameView(to chat.Seat, now time.Time) *GameView {
	p := &r.play
	v := &GameView{Phase: "none", Wins: pairOf(p.record.Wins, to), Streak: p.record.StreakOf(to)}
	for k, w := range p.record.Each {
		if v.Each == nil {
			v.Each = map[string]Pair{}
		}
		v.Each[string(k)] = pairOf(w, to)
	}
	if p.asked {
		v.Kind, v.Phase, v.By = string(p.kind), "asked", side(p.from, to)
		return v
	}
	if p.talk != nil {
		r.talkView(v, to)
		return v
	}
	m := p.match
	if m == nil {
		return v
	}

	v.Kind, v.Lang, v.Phase, v.Points = string(m.Kind), string(m.Lang), string(m.Phase), pairOf(m.Points, to)
	v.Rematch = Pair{Me: flag(m.Rematch[to]), Them: flag(m.Rematch[to.Other()])}
	if !m.Until.IsZero() {
		v.Left = int(max(0, m.Until.Sub(now).Milliseconds()))
	}
	switch {
	case m.Kind == game.Doodle && (m.Phase == game.Playing || m.Phase == game.Pause):
		v.Round, v.Rounds, v.Draw, v.Solved = m.Round(), game.DoodleRounds, m.Drawer() == to, m.Solved()
		if w := m.Word(); v.Draw || m.Phase == game.Pause {
			v.Word = &WordView{ID: w.ID, EN: w.EN}
		} else {
			id, en := m.Hint(now)
			v.Hint = &WordView{ID: id, EN: en}
		}
		for _, g := range m.Guesses() {
			v.Guesses = append(v.Guesses, GuessView{Text: g.Text, Close: g.Close})
		}
	case m.Kind == game.Chain && m.Phase != game.Versus:
		for _, w := range m.Chain() {
			cw := ChainWord{Word: w.Word, Me: w.From == to}
			for s, rc := range w.Reacts {
				if rc.Cipher != "" {
					cw.Reacts = append(cw.Reacts, React{From: side(chat.Seat(s), to), Cipher: rc.Cipher, IV: rc.IV})
				}
			}
			v.Words = append(v.Words, cw)
		}
		v.Letter, v.Turn = string(m.Letter()), m.Turn() == to && m.Phase == game.Playing
		v.Lives = Pair{Me: m.Lives(to), Them: m.Lives(to.Other())}
	case m.Kind == game.Quiz && (m.Phase == game.Playing || m.Phase == game.Pause):
		q := m.Quiz()
		opts := make([]WordView, 4)
		for i, o := range q.Options {
			opts[i] = wordOf(o)
		}
		ans := -1
		if m.Phase == game.Pause {
			ans = q.Answer
		}
		v.Round, v.Rounds = m.QuizRound(), game.QuizRounds
		v.Quiz = &QuizView{
			Cat: wordOf(q.Cat), Q: wordOf(q.Q), Options: opts,
			Choice: m.QuizChoice(to), Them: m.QuizChoice(to.Other()) != -1, Answer: ans,
		}
	case m.Kind == game.Four && m.Phase != game.Versus:
		v.Turn = m.FourTurn() == to && m.Phase == game.Playing
		v.Four = &FourView{Board: m.FourBoard(to), Moves: m.FourMoves(), Last: m.FourLast(), Win: m.FourWin()}
	case m.Kind == game.Wordle && m.Phase != game.Versus:
		wv := &WordleView{Theirs: m.WordleTheirMarks(to)}
		for _, g := range m.WordleMine(to) {
			wv.Mine = append(wv.Mine, WordleRow{Word: g.Word, Marks: g.Marks})
		}
		if m.Phase == game.Pause || m.Phase == game.Over {
			wv.Answer = m.WordleSecret()
		}
		v.Wordle = wv
	}
	if m.Phase == game.Over || ((m.Kind == game.Four || m.Kind == game.Wordle) && m.Phase == game.Pause) {
		v.Result = map[int]string{int(to): "win", int(to.Other()): "lose", game.Tie: "tie"}[m.Winner]
	}

	return v
}
