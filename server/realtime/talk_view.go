package realtime

import (
	"app/domain/chat"
	"app/domain/game"
)

// TalkView is a Ngobrol game as one person sees it. The other's answer
// comes only once both answered; the lie only once it's guessed, except to
// the one who wrote it.
type TalkView struct {
	Round    int          `json:"round"`
	Rounds   int          `json:"rounds,omitempty"` // none for Two Truths: it goes on
	After    int          `json:"after"`            // the card sits under this message
	Question *WordView    `json:"question,omitempty"`
	Options  []WordView   `json:"options,omitempty"`  // This or That: the two
	Answered Pair         `json:"answered"`           // 1 once that side answered (or picked)
	Mine     *game.Sealed `json:"mine,omitempty"`     // Same Question: your answer
	Theirs   *game.Sealed `json:"theirs,omitempty"`   // and theirs, once both answered
	MineRef  int          `json:"mineRef,omitempty"`  // negative ref for your answer once revealed
	TheirRef int          `json:"theirRef,omitempty"` // negative ref for theirs once revealed
	Next     Pair         `json:"next"`               // 1 once that side wants the next question
	Choice   int          `json:"choice"`             // This or That: your pick, -1 for none
	Past     []PastPick   `json:"past,omitempty"`     // This or That: the rounds before
	Rated    []RatedPick  `json:"rated,omitempty"`    // Rate It: the rounds before
	Alike    int          `json:"alike"`              // This or That: picks that were the same
	Write    bool         `json:"write,omitempty"`    // Two Truths: you write this round
	Lines    *game.Sealed `json:"lines,omitempty"`    // Two Truths: the three lines
	LineRefs []int        `json:"lineRefs,omitempty"` // negative refs for the 3 lines once guessed
	Lie      int          `json:"lie"`                // which line is the lie, or -1
	Guess    int          `json:"guess"`              // the guess, or -1
}

// PastPick is a finished This or That round.
type PastPick struct {
	Options [2]WordView `json:"options"`
	Mine    int         `json:"mine"`
	Theirs  int         `json:"theirs"`
	Alike   bool        `json:"alike"`
	Ref     int         `json:"ref,omitempty"`
}

// RatedPick is a finished Rate It round.
type RatedPick struct {
	Thing  WordView `json:"thing"`
	Mine   int      `json:"mine"`
	Theirs int      `json:"theirs"`
	Ref    int      `json:"ref,omitempty"`
}

func wordOf(l game.Line) WordView { return WordView{ID: l.ID, EN: l.EN} }

func sealedOf(s game.Sealed) *game.Sealed {
	if s.Cipher == "" {
		return nil
	}

	return &s
}

// talkView fills v with the room's Ngobrol game as seat to sees it.
func (r *room) talkView(v *GameView, to chat.Seat) {
	t := r.play.talk
	v.Kind, v.Phase = string(t.Kind), "talk"
	if t.Over {
		v.Phase = "over"
	}
	tv := &TalkView{Round: t.Round, After: t.After, Choice: -1, Lie: -1, Guess: -1}
	switch t.Kind {
	case game.Same:
		q := wordOf(t.Question())
		tv.Rounds, tv.Question = game.SameRounds, &q
		tv.Answered = Pair{Me: flag(t.Answered(to)), Them: flag(t.Answered(to.Other()))}
		tv.Next = Pair{Me: flag(t.WantsNext(to)), Them: flag(t.WantsNext(to.Other()))}
		a := t.Answers()
		tv.Mine = sealedOf(a[to])
		if t.Revealed() {
			refs := t.AnswerRefs()
			tv.Theirs, tv.MineRef, tv.TheirRef = sealedOf(a[to.Other()]), refs[to], refs[to.Other()]
		}
	case game.ThisOr:
		p := t.Pair()
		tv.Rounds, tv.Options, tv.Choice, tv.Alike = game.ThisOrRounds, []WordView{wordOf(p.A), wordOf(p.B)}, t.Chose(to), t.Alike()
		tv.Answered = Pair{Me: flag(t.Chose(to) != -1), Them: flag(t.Chose(to.Other()) != -1)}
		for _, past := range t.Rounds() {
			tv.Past = append(tv.Past, PastPick{
				Options: [2]WordView{wordOf(past.Pair.A), wordOf(past.Pair.B)},
				Mine:    past.Picks[to],
				Theirs:  past.Picks[to.Other()],
				Alike:   past.Alike,
				Ref:     past.Ref,
			})
		}
	case game.Truths:
		tv.Write, tv.Lines, tv.Guess = t.Writer() == to, sealedOf(t.Lines()), t.Guessed()
		if tv.Write || tv.Guess != -1 {
			tv.Lie = t.Lie()
		}
		if tv.Guess != -1 {
			refs := t.LineRefs()
			tv.LineRefs = refs[:]
		}
	case game.Rate:
		q := wordOf(t.Thing())
		tv.Rounds, tv.Question, tv.Choice = game.RateRounds, &q, t.Chose(to)
		tv.Answered = Pair{Me: flag(t.Chose(to) != -1), Them: flag(t.Chose(to.Other()) != -1)}
		for _, past := range t.RatedRounds() {
			tv.Rated = append(tv.Rated, RatedPick{
				Thing: wordOf(past.Thing), Mine: past.Scores[to], Theirs: past.Scores[to.Other()], Ref: past.Ref,
			})
		}
	}
	v.Talk = tv
}
