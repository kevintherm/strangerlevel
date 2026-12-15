package realtime

import (
	"fmt"
	"time"

	"app/domain/call"
	"app/domain/chat"
	"app/domain/game"
)

// newContactRoom hosts live games and video calls for a saved contact pair.
// Seats store owner IDs rather than device IDs.
func newContactRoom(h *Hub, id int, a, b string, turns, lastSeq int) *room {
	if a > b {
		a, b = b, a
	}
	return &room{
		id: fmt.Sprintf("c-%d", id), hub: h, contact: id, contactOnly: true, contactSeq: lastSeq,
		turns: chat.RestoreTurns(chat.SavedTurns{Count: turns, Started: turns > 0}),
		seats: [2]*seat{{device: a}, {device: b}}, ops: make(chan func(), 64), done: make(chan struct{}), began: time.Now(),
	}
}

func (r *room) contactLoop() {
	for !r.over {
		var ticked, rang <-chan time.Time
		if r.play.timer != nil {
			ticked = r.play.timer.C
		}
		if r.ring != nil {
			rang = r.ring.C
		}
		select {
		case op := <-r.ops:
			op()
		case <-ticked:
			r.play.timer = nil
			r.tickGame(time.Now())
		case <-rang:
			r.ring = nil
			r.ringOut(time.Now())
		}
	}
	for _, t := range []*time.Timer{r.play.timer, r.ring} {
		if t != nil {
			t.Stop()
		}
	}
	close(r.done)
}

func (h *Hub) contactOf(who string, id int) (ContactInfo, bool) {
	for _, k := range h.people.List(who) {
		if k.ID == id {
			return k, true
		}
	}
	return ContactInfo{}, false
}

// handleContactLive runs a Lv 3 game or Lv 4 video call inside a saved contact.
func (h *Hub) handleContactLive(c *conn, m Message) {
	info, ok := h.contactOf(c.who, m.Contact)
	if !ok {
		c.send(Message{Type: TypeError, Reason: ErrInvalid, Contact: m.Contact})
		return
	}
	initiating := (m.Type == TypeGame && m.Act == "invite") || (m.Type == TypeCall && (m.Act == "ask" || m.Act == "voice"))
	if initiating && !h.isOnline(info.Other) {
		c.send(Message{Type: TypeError, Reason: ErrOffline, Contact: m.Contact})
		return
	}
	lastSeq := 0
	if info.Last != nil {
		lastSeq = info.Last.Seq
	}
	rm := h.liveRoom(info.ID, c.who, info.Other, info.Turns, lastSeq, initiating)
	if rm == nil {
		c.send(Message{Type: TypeError, Reason: ErrInvalid, Contact: m.Contact})
		return
	}
	rm.do(func() {
		now := time.Now()
		if info.Turns > rm.turns.Count() {
			rm.turns = chat.RestoreTurns(chat.SavedTurns{Count: info.Turns, Started: true})
		}
		if lastSeq > rm.contactSeq {
			rm.contactSeq = lastSeq
		}
		s, seat := rm.seatOf(c.who)
		if s == nil {
			return
		}
		switch m.Type {
		case TypeGame:
			rm.gameFrom(seat, m, now)
		case TypeInk:
			rm.inkFrom(seat, m.Ink, now)
		case TypeCall:
			rm.callFrom(seat, m, now)
		case TypeSignal:
			rm.signalFrom(seat, m)
		}
	})
}

func (h *Hub) liveRoom(id int, a, b string, turns, lastSeq int, create bool) *room {
	h.mu.Lock()
	defer h.mu.Unlock()
	rm := h.live[id]
	if rm != nil || !create {
		return rm
	}
	rm = newContactRoom(h, id, a, b, turns, lastSeq)
	h.live[id] = rm
	go rm.contactLoop()
	return rm
}

func (h *Hub) syncContactLive(c *conn, id int) {
	if rm := h.liveRoom(id, "", "", 0, 0, false); rm != nil {
		rm.do(func() {
			if s, seat := rm.seatOf(c.who); s != nil {
				now := time.Now()
				rm.sendGame(seat, now, true)
				rm.sendCall(seat, now, true)
			}
		})
	}
}

func (h *Hub) syncContactTurns(id, turns int, counted bool, seq int) {
	if rm := h.liveRoom(id, "", "", 0, 0, false); rm != nil {
		rm.do(func() {
			if seq > rm.contactSeq {
				rm.contactSeq = seq
			}
			if counted && turns > rm.turns.Count() {
				rm.turns = chat.RestoreTurns(chat.SavedTurns{Count: turns, Started: true})
			}
		})
	}
}

func (h *Hub) dropContactLive(id int) {
	h.mu.Lock()
	rm := h.live[id]
	delete(h.live, id)
	h.mu.Unlock()
	if rm != nil {
		rm.stopContactLive("")
	}
}

func (h *Hub) dropOwnerLive(who string) {
	h.mu.Lock()
	var drop []*room
	for id, rm := range h.live {
		if rm.seats[0].device == who || rm.seats[1].device == who {
			delete(h.live, id)
			drop = append(drop, rm)
		}
	}
	h.mu.Unlock()
	for _, rm := range drop {
		rm.stopContactLive(who)
	}
}

func (r *room) stopContactLive(left string) {
	r.do(func() {
		now := time.Now()
		if r.call.State != call.None && r.hangUp(now) {
			r.callChanged(now)
		}
		p, changed := &r.play, false
		if p.asked {
			p.asked, changed = false, true
		}
		if p.match != nil && p.match.Phase != game.Over {
			_, s := r.seatOf(left)
			if p.match.Quit(s) {
				r.gameOver()
				changed = true
			}
		}
		if p.talk != nil && !p.talk.Over {
			p.talk.Stop()
			changed = true
		}
		if changed {
			r.gameChanged(now)
		}
		r.over = true
	})
}
