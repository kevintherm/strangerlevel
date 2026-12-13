package realtime

// receive handles one message from a phone. Rooms check everything about
// a chat message themselves; here only the shape and the target are checked.
func (h *Hub) receive(c *conn, m Message) {
	switch m.Type {
	case TypePing:
		c.send(Message{Type: TypePong})

	case TypeFind:
		h.lookAgain(c)

	case TypeCancel:
		h.match.leave(c)

	case TypeBlock, TypeReport:
		if rm := h.roomOf(c.device); rm != nil {
			rm.handle(c, m)
		} else {
			h.punishAfter(c, m)
		}

	case TypeSay, TypeVoice, TypeReact, TypeKey, TypeResume, TypeLeave:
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
