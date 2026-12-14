package realtime

import (
	"time"

	"app/domain/chat"
	"app/domain/game"
)

const (
	inkPoints   = 256   // numbers in one ink message: 128 x, y pairs
	inkRound    = 40000 // numbers kept for a round, to redraw after a reconnect
	inkStrokes  = 600
	inkPerSec   = 40 // ink messages a second; more are dropped
	inkMaxCoord = 1000
)

// inkLog is the drawing of the current Doodle Duel round.
type inkLog struct {
	strokes []Ink
	points  int
	second  time.Time
	sent    int
}

// inkFrom passes the drawer's ink on to the guesser and keeps it for a
// reconnect. Anything else is dropped without a word: ink is sent many
// times a second, and the next piece will do.
func (r *room) inkFrom(from chat.Seat, k *Ink, now time.Time) {
	m, l := r.play.match, &r.play.ink
	if k == nil || m == nil || m.Kind != game.Doodle || m.Phase != game.Playing || m.Drawer() != from || !validInk(k) {
		return
	}
	if now.Sub(l.second) >= time.Second {
		l.second, l.sent = now, 0
	}
	if l.sent++; l.sent > inkPerSec {
		return
	}

	switch {
	case k.Clear:
		l.strokes, l.points = nil, 0
	case k.Undo:
		kept := l.strokes[:0]
		for _, s := range l.strokes {
			if s.S != k.S {
				kept = append(kept, s)
			} else {
				l.points -= len(s.P)
			}
		}
		l.strokes = kept
	default:
		if l.points+len(k.P) > inkRound || len(l.strokes) >= inkStrokes {
			return
		}
		l.strokes = append(l.strokes, *k)
		l.points += len(k.P)
	}
	r.send(from.Other(), Message{Type: TypeInk, Ink: k})
}

func validInk(k *Ink) bool {
	if k.S < 0 || k.C < 0 || k.C > 3 || k.W < 0 || k.W > 2 || len(k.P) > inkPoints || len(k.P)%2 != 0 {
		return false
	}
	if !k.Undo && !k.Clear && len(k.P) == 0 {
		return false
	}
	for _, v := range k.P {
		if v < 0 || v > inkMaxCoord {
			return false
		}
	}

	return true
}
