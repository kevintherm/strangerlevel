package realtime

import (
	"encoding/base64"
	"time"

	"app/domain/chat"
	"app/domain/contact"
	"app/domain/safety"
	"app/domain/stats"
)

// contactChat handles a message about one of c's contacts. Contact chats
// aren't rooms: both people may be offline, so every message is kept.
func (h *Hub) contactChat(c *conn, m Message) {
	refuse := func() { c.send(Message{Type: TypeError, Reason: ErrInvalid, ID: m.ID, Contact: m.Contact}) }

	switch m.Type {
	case TypeHistory:
		notes, more, ok := h.people.History(c.who, m.Contact, m.Before)
		if !ok {
			refuse()
			return
		}
		out := Message{Type: TypeHistory, Contact: m.Contact, Before: m.Before, More: more, Msgs: []Message{}}
		for _, n := range notes {
			out.Msgs = append(out.Msgs, n.Message(m.Contact, c.who))
		}
		c.send(out)
		if m.Before == 0 {
			h.syncContactLive(c, m.Contact)
		}

	case TypeGame, TypeInk, TypeCall, TypeSignal:
		h.handleContactLive(c, m)

	case TypeSay, TypeVoice:
		h.post(c, m, refuse)

	case TypeReact:
		if m.Text != "" && !chat.ValidEmoji(m.Text) {
			refuse()
			return
		}
		other, ok := h.people.React(c.who, m.Contact, m.Seq, m.Text)
		if !ok {
			refuse()
			return
		}
		h.tell(c.who, Message{Type: TypeReacted, Contact: m.Contact, Seq: m.Seq, From: "me", Text: m.Text})
		h.tell(other, Message{Type: TypeReacted, Contact: m.Contact, Seq: m.Seq, From: "them", Text: m.Text})

	case TypeRead:
		h.people.Read(c.who, m.Contact, m.Seq)

	case TypeRename:
		name, ok := contact.CleanName(m.Name)
		if !ok || !h.people.Rename(c.who, m.Contact, name) {
			refuse()
			return
		}
		h.tell(c.who, Message{Type: TypeContacts, Contacts: h.listContacts(c.who)})

	case TypeForget, TypeBlock, TypeReport:
		punish := map[string]string{TypeBlock: TypeBlock, TypeReport: TypeReport}[m.Type]
		if m.Type == TypeReport && !safety.ValidReason(m.Reason) {
			refuse()
			return
		}
		other, ok := h.people.Forget(c.who, m.Contact, punish, m.Reason)
		if !ok {
			refuse()
			return
		}
		h.dropContactLive(m.Contact)
		h.tell(c.who, Message{Type: TypeForgot, Contact: m.Contact})
		h.tell(other, Message{Type: TypeForgot, Contact: m.Contact})

	default:
		refuse()
	}
}

// post keeps a message or voice note to a contact and gives it to both.
func (h *Hub) post(c *conn, m Message, refuse func()) {
	n := Note{ID: m.ID, Re: m.Re}
	switch {
	case m.ID == "" || len(m.ID) > 64:
		refuse()
		return
	case m.Type == TypeSay && !chat.ValidText(m.Text):
		refuse()
		return
	case m.Type == TypeSay:
		n.Text = m.Text
	default:
		audio, ok := validAudio(m.Audio, m.Ms)
		if !ok {
			refuse()
			return
		}
		n.Audio, n.Ms = audio, m.Ms
	}
	if !c.limit.Allow(time.Now()) {
		c.send(Message{Type: TypeError, Reason: ErrSlowDown, ID: m.ID, Contact: m.Contact})
		return
	}

	p, ok := h.people.Post(c.who, m.Contact, n)
	if !ok {
		refuse()
		return
	}
	h.count.Add(stats.ContactNotes, 1)
	h.syncContactTurns(m.Contact, p.XP.Turns, p.Counted, p.Note.Seq)
	for _, to := range []string{c.who, p.Other} {
		h.tell(to, p.Note.Message(m.Contact, to))
		if p.Counted {
			h.tell(to, p.XP)
		}
	}
}

// validAudio decodes a voice note's bundle for a contact: like a stranger's
// voice note, but not encrypted.
func validAudio(audio string, ms int) ([]byte, bool) {
	length := time.Duration(ms) * time.Millisecond
	if length < chat.MinVoice || length > chat.MaxVoice || len(audio) > base64.StdEncoding.EncodedLen(chat.MaxVoiceBytes) {
		return nil, false
	}
	raw, err := base64.StdEncoding.DecodeString(audio)

	return raw, err == nil && len(raw) > 0
}
