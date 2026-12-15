package realtime

import (
	"app/domain/chat"
	"app/domain/contact"
)

// Keeping is a saved chat going into the contact's history (owner's call,
// 2026-12-15): once both saved, a phone hands over the room key, so the room
// can open what it still remembers, and every later message, and keep it.
type Keeping struct {
	Key  []byte
	Upto int         // the last message kept
	Seqs map[int]int // this chat's numbers to the contact chat's
}

// keepFrom takes the room key from seat from, once they're contacts. A key
// that can't open the chat is refused.
func (r *room) keepFrom(from chat.Seat, k string) {
	key, ok := chat.RoomKey(k)
	if !ok || r.offer.For(from) != contact.Saved || r.contact == 0 {
		r.send(from, Message{Type: TypeError, Reason: ErrInvalid})
		return
	}
	if r.keep.Key != nil {
		return // the other phone was first
	}
	for _, e := range r.log.After(0) {
		if e.Cipher == "" {
			continue
		}
		if _, ok := chat.Open(key, r.id, e.Cipher, e.IV); !ok {
			r.send(from, Message{Type: TypeError, Reason: ErrInvalid})
			return
		}
		break
	}
	r.keep.Key = key
	r.carry()
}

// carry keeps the messages after the last one kept in the contact's chat.
func (r *room) carry() {
	if r.keep.Key == nil || r.contact == 0 {
		return
	}
	var who [2]string
	for i, s := range r.seats {
		who[i], _ = r.hub.people.Who(s.device)
	}
	var notes []Note
	for _, e := range r.log.After(r.keep.Upto) {
		r.keep.Upto = e.Seq
		n := Note{Seq: e.Seq, By: who[e.From], ID: e.ID, Text: e.Text, Ms: e.Ms, Re: e.Re, At: e.At}
		if e.Cipher != "" {
			plain, ok := chat.Open(r.keep.Key, r.id, e.Cipher, e.IV)
			switch {
			case !ok:
				continue
			case e.Ms > 0:
				n.Audio = plain
			default:
				n.Text = string(plain)
			}
		}
		for s, rc := range e.Reacts {
			if emoji, ok := chat.Open(r.keep.Key, r.id, rc.Cipher, rc.IV); ok && rc.Cipher != "" {
				if n.Reacts == nil {
					n.Reacts = map[string]string{}
				}
				n.Reacts[who[s]] = string(emoji)
			}
		}
		notes = append(notes, n)
	}
	if len(notes) == 0 {
		return
	}
	if r.keep.Seqs == nil {
		r.keep.Seqs = map[int]int{}
	}
	r.hub.people.Carry(r.contact, notes, r.keep.Seqs)
	for _, w := range who {
		r.hub.tell(w, Message{Type: TypeContacts, Contacts: r.hub.people.List(w)})
	}
}

// keepReact keeps a reaction to a kept message: emoji, or "" taken back.
func (r *room) keepReact(from chat.Seat, seq int, rc chat.Reaction) {
	at, ok := r.keep.Seqs[seq]
	if r.keep.Key == nil || !ok {
		return
	}
	var emoji []byte
	if rc.Cipher != "" {
		if emoji, ok = chat.Open(r.keep.Key, r.id, rc.Cipher, rc.IV); !ok {
			return
		}
	}
	who, _ := r.hub.people.Who(r.seats[from].device)
	r.hub.people.React(who, r.contact, at, string(emoji))
}
