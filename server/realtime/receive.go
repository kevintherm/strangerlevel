package realtime

import (
	"app/domain/game"
	"app/domain/mood"
)

// receive handles one message from a phone. Rooms check everything about
// a chat message themselves; here only the shape and the target are checked.
func (h *Hub) receive(c *conn, m Message) {
	if m.Contact != 0 {
		h.contactChat(c, m)
		return
	}

	switch m.Type {
	case TypePing:
		c.send(Message{Type: TypePong})

	case TypeFind:
		if md, ok := mood.Parse(m.Mood); ok {
			h.lookAgain(c, md, game.ParseLang(m.Lang))
		} else {
			c.send(Message{Type: TypeError, Reason: ErrInvalid})
		}

	case TypeCancel:
		h.match.leave(c)

	case TypeBlock, TypeReport:
		if rm := h.roomOf(c.device); rm != nil {
			rm.handle(c, m)
		} else {
			h.punishAfter(c, m)
		}

	case TypeContacts:
		c.send(Message{Type: TypeContacts, Contacts: h.listContacts(c.who)})

	case TypeSignOut:
		h.people.SignOut(c.device)
		c.send(Message{Type: TypeSignOut})

	case TypeSay, TypeVoice, TypeReact, TypeKey, TypeKeep, TypeResume, TypeLeave, TypeSave, TypeUnsave, TypeGame, TypeInk, TypeCall, TypeSignal:
		rm := h.roomOf(c.device)
		switch {
		case rm != nil:
			rm.handle(c, m)
		case m.Type == TypeLeave:
			c.send(Message{Type: TypeEnded, Reason: EndedSelf})
		case m.Type == TypeResume:
			c.send(Message{Type: TypeEnded, Reason: EndedGone})
		default:
			c.send(Message{Type: TypeError, Reason: ErrInvalid, ID: m.ID})
		}

	default:
		c.send(Message{Type: TypeError, Reason: ErrInvalid})
	}
}
