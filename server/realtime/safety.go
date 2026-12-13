package realtime

import (
	"time"

	"app/domain/chat"
	"app/domain/safety"
)

// Safety keeps blocks, reports and bans. models.Safety stores them in
// SQLite. Every method may be called from many goroutines at once; a store
// that fails logs it and answers as if nothing were there.
type Safety interface {
	// BannedUntil is when the device's ban ends; zero when it has none.
	BannedUntil(device string) time.Time
	// Blocked reports whether either device blocked the other.
	Blocked(a, b string) bool
	Block(by, other string)
	// Report also blocks, and bans the reported device when enough
	// different devices reported it.
	Report(r Report)
}

// Report is everything a report keeps.
type Report struct {
	By, Against, Reason string
	Messages            []ReportedMessage // the chat's first, unencrypted messages
}

type ReportedMessage struct {
	From string    `json:"from"` // "reporter" or "reported"
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

// after is what a device can still act on once its chat ended: it may
// block or report the person it just talked to, until it looks again.
type after struct {
	partner  string
	messages []ReportedMessage
}

// after is the chat as seat i would report it. It runs in the room's goroutine.
func (r *room) after(i chat.Seat) after {
	a := after{partner: r.seats[i.Other()].device}
	for _, e := range r.log.First() {
		from := "reported"
		if e.From == i {
			from = "reporter"
		}
		a.messages = append(a.messages, ReportedMessage{From: from, Text: e.Text, At: e.At})
	}

	return a
}

// punish blocks or reports a.partner for device by. It returns the reason
// by's chat ends with, or "" when the report's reason is invalid.
func punish(s Safety, by string, a after, m Message) string {
	if m.Type == TypeBlock {
		s.Block(by, a.partner)
		return EndedBlocked
	}
	if !safety.ValidReason(m.Reason) {
		return ""
	}
	s.Report(Report{By: by, Against: a.partner, Reason: m.Reason, Messages: a.messages})

	return EndedReported
}

// punishAfter handles a block or report sent after the chat ended.
func (h *Hub) punishAfter(c *conn, m Message) {
	h.mu.Lock()
	a, ok := h.last[c.device]
	h.mu.Unlock()

	reason := ""
	if ok {
		reason = punish(h.safety, c.device, a, m)
	}
	if reason == "" {
		c.send(Message{Type: TypeError, Reason: ErrInvalid})
		return
	}
	c.send(Message{Type: TypeEnded, Reason: reason})
}

// banned tells c when its ban ends, if it has one.
func (h *Hub) banned(c *conn) bool {
	until := h.safety.BannedUntil(c.device)
	if !time.Now().Before(until) {
		return false
	}
	c.send(Message{Type: TypeBanned, Until: until.UnixMilli()})

	return true
}
