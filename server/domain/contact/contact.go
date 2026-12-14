// Package contact holds the rules for saving each other as contacts: both
// people must agree, each may ask once a chat, and each names the other
// privately. Pure Go, like all of domain/.
package contact

import (
	"strings"
	"unicode/utf8"

	"app/domain/chat"
)

// MaxName is the longest private name for a contact, in characters.
const MaxName = 40

// State is where asking to save each other stands, from one person's side.
type State string

const (
	None    State = ""        // nobody asked yet
	Asked   State = "asked"   // you asked: waiting for them
	Request State = "request" // they asked: waiting for you
	Closed  State = "closed"  // someone said no or took it back: no more asking this chat
	Saved   State = "saved"   // you're contacts
)

// Offer is the asking in one chat. Its zero value is nobody asked yet.
type Offer struct {
	asker  chat.Seat
	asked  bool
	closed bool
	saved  bool
	after  int
}

// Ask is a "save" from seat s: an ask, or a yes to the other's ask. after
// is the chat's last message, kept from the first ask. It reports whether
// anything changed.
func (o *Offer) Ask(s chat.Seat, after int) bool {
	switch {
	case o.closed || o.saved:
		return false
	case !o.asked:
		o.asker, o.asked, o.after = s, true, after
	case o.asker != s:
		o.saved = true
	default:
		return false
	}

	return true
}

// Drop is an "unsave": the asker takes it back, or the other says no.
// Either way, nobody can ask again in this chat.
func (o *Offer) Drop(chat.Seat) bool {
	if !o.asked || o.closed || o.saved {
		return false
	}
	o.closed = true

	return true
}

// After is the message the first ask came after: both phones show the
// offer there, so later messages go under it.
func (o *Offer) After() int { return o.after }

// SavedOffer is an Offer written down while the server restarts.
type SavedOffer struct {
	Asker                chat.Seat
	Asked, Closed, Saved bool
	After                int
}

// Save writes o down.
func (o *Offer) Save() SavedOffer {
	return SavedOffer{Asker: o.asker, Asked: o.asked, Closed: o.closed, Saved: o.saved, After: o.after}
}

// RestoreOffer picks up where Save left off.
func RestoreOffer(s SavedOffer) Offer {
	return Offer{asker: s.Asker, asked: s.Asked, closed: s.Closed, saved: s.Saved, after: s.After}
}

// For is the offer as seat s sees it.
func (o *Offer) For(s chat.Seat) State {
	switch {
	case o.saved:
		return Saved
	case o.closed:
		return Closed
	case !o.asked:
		return None
	case o.asker == s:
		return Asked
	default:
		return Request
	}
}

// CleanName trims a private name and reports whether it may be kept. An
// empty name is allowed: the phone then shows a default one.
func CleanName(name string) (string, bool) {
	name = strings.Join(strings.Fields(name), " ")

	return name, utf8.ValidString(name) && utf8.RuneCountInString(name) <= MaxName
}
