package realtime

import (
	"slices"
	"time"

	"app/domain/game"
	"app/domain/mood"
)

// matchmaker pairs people in the same language pool (Indonesian vs Global) who
// want the same mood, in the order they arrived, and anyone in that pool once
// someone has waited mood.Patience. Pools stay strictly separated.
type matchmaker struct {
	ops      chan func()
	queue    []waiting
	start    func(a, b *conn, moods [2]mood.Mood, lang game.Lang) (okA, okB bool)
	blocked  func(a, b string) bool
	patience time.Duration
}

// waiting is someone in the queue.
type waiting struct {
	c     *conn
	mood  mood.Mood
	lang  game.Lang
	since time.Time
}

func newMatchmaker(start func(a, b *conn, moods [2]mood.Mood, lang game.Lang) (bool, bool), blocked func(a, b string) bool) *matchmaker {
	m := &matchmaker{ops: make(chan func(), 256), start: start, blocked: blocked, patience: mood.Patience}
	go func() {
		for op := range m.ops {
			op()
		}
	}()

	return m
}

// join queues c in lang's pool, or seats it with someone waiting in the same pool.
func (m *matchmaker) join(c *conn, md mood.Mood, lang game.Lang) {
	m.ops <- func() {
		m.drop(func(w waiting) bool { return w.c.device == c.device })
		me := waiting{c: c, mood: md, lang: lang, since: time.Now()}
		if m.seat(me, me.since) {
			return
		}

		m.queue = append(m.queue, me)
		c.send(Message{Type: TypeWaiting})
		if md != mood.Any {
			// Nobody else may come along: look again once their patience runs
			// out, and tell them if they are now looking for anyone.
			time.AfterFunc(m.patience, func() {
				m.ops <- func() {
					m.settle()
					if slices.ContainsFunc(m.queue, func(w waiting) bool { return w.c == c && w.since == me.since }) {
						c.send(Message{Type: TypeWaiting, Wide: true})
					}
				}
			})
		}
	}
}

// leave takes c out of the queue, if it is there.
func (m *matchmaker) leave(c *conn) {
	m.ops <- func() {
		m.drop(func(w waiting) bool { return w.c == c })
	}
}

// seat tries to start a chat for me with someone in the queue: the same mood
// first, then anyone, if one of them has waited long enough. It reports
// false when me should wait.
func (m *matchmaker) seat(me waiting, now time.Time) bool {
	for _, sameOnly := range []bool{true, false} {
		for i := 0; i < len(m.queue); i++ {
			other := m.queue[i]
			if other.lang != me.lang {
				continue
			}
			waited := now.Sub(earlier(other.since, me.since))
			fits := mood.Same(other.mood, me.mood) || !sameOnly && mood.Fits(other.mood, me.mood, waited, m.patience)
			if !fits || m.blocked(other.c.device, me.c.device) {
				continue
			}
			okOther, okMe := m.start(other.c, me.c, [2]mood.Mood{other.mood, me.mood}, me.lang)
			if !okOther {
				m.queue = slices.Delete(m.queue, i, i+1)
				i--
				continue
			}
			if okMe {
				m.queue = slices.Delete(m.queue, i, i+1)
			}
			return true // matched, or me itself can no longer be matched
		}
	}

	return false
}

// settle pairs people already waiting whose patience ran out.
func (m *matchmaker) settle() {
	now := time.Now()
	for i := 0; i < len(m.queue); i++ {
		w := m.queue[i]
		m.queue = slices.Delete(m.queue, i, i+1)
		if m.seat(w, now) {
			i = -1 // the queue changed: start over
			continue
		}
		m.queue = slices.Insert(m.queue, i, w)
	}
}

// earlier is whichever of a and b came first.
func earlier(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}

	return b
}

func (m *matchmaker) drop(match func(waiting) bool) {
	m.queue = slices.DeleteFunc(m.queue, match)
}
