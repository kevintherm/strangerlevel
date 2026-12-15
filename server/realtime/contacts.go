package realtime

import (
	"time"

	"app/domain/chat"
)

// Contacts keeps saved contacts and their chats; models.Contacts stores
// them in SQLite, readable (owner's call, 2026-12-14). A contact belongs to
// an owner, the "who" that Who gives a device: the device itself, or the
// Google account it signed in with. Every method may be called from many
// goroutines at once; a store that fails logs it and answers as if nothing
// were there.
type Contacts interface {
	Who(device string) (who string, signed bool)
	SignOut(device string)
	// Save makes the two people of a chat each other's contacts, carrying
	// over the chat's turns. It returns the contact, or 0 when it failed.
	Save(a, b Saving, turns chat.SavedTurns) int
	List(who string) []ContactInfo
	// History is up to a page of messages older than before (0: the newest),
	// oldest first, and whether there are older ones.
	History(who string, id, before int) (notes []Note, more, ok bool)
	// Post keeps a message, once per client ID, and counts its turn.
	Post(who string, id int, n Note) (Posted, bool)
	// Carry keeps notes from the stranger chat in contact id's chat, oldest
	// first, without counting turns: they were counted there. A note's Seq
	// and Re are the stranger chat's numbers; seqs maps them to the contact
	// chat's, and Carry adds the new ones.
	Carry(id int, notes []Note, seqs map[int]int)
	React(who string, id, seq int, emoji string) (other string, ok bool)
	Read(who string, id, seq int)
	Rename(who string, id int, name string) bool
	// Forget deletes the contact and its chat for both. A block or a report
	// (reason) also keeps their devices apart.
	Forget(who string, id int, punish, reason string) (other string, ok bool)
}

// Saving is one person in the chat being saved.
type Saving struct{ Device, Country string }

// ContactInfo is one contact as its owner sees it.
type ContactInfo struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"` // what the owner calls them; "" for the default
	Country string   `json:"country"`
	Level   int      `json:"level"`
	Turns   int      `json:"turns"`
	Start   int      `json:"start"`
	Next    int      `json:"next"`
	Unread  int      `json:"unread"`
	At      int64    `json:"at"` // the last message, Unix milliseconds
	Online  bool     `json:"online,omitempty"`
	Photo   bool     `json:"photo,omitempty"` // both have uploaded a photo
	Last    *Message `json:"last,omitempty"`
	Other   string   `json:"-"`
}

// Note is one message of a contact's chat. By is its author's owner.
type Note struct {
	Seq    int
	By     string
	ID     string
	Text   string
	Ms     int
	Audio  []byte // a voice note's bundle, only when posting
	Re     int
	At     time.Time
	Reacts map[string]string // owner to emoji
}

// Posted is a kept message and what it did to the contact's level.
type Posted struct {
	Note    Note
	Other   string
	Counted bool
	XP      Message
}

// Message is n as seen by the owner to.
func (n Note) Message(contact int, to string) Message {
	m := Message{Type: TypeMsg, Contact: contact, Seq: n.Seq, From: "them", Text: n.Text, Ms: n.Ms, Re: n.Re, At: n.At.UnixMilli()}
	if n.By == to {
		m.From, m.ID = "me", n.ID
	}
	for who, emoji := range n.Reacts {
		m.Reacts = append(m.Reacts, React{From: map[bool]string{true: "me", false: "them"}[who == to], Emoji: emoji})
	}

	return m
}
