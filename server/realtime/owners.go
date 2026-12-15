package realtime

// own and disown keep track of each contacts owner's live connections: a
// Google account may be open on several devices. Both run under h.mu.
func (h *Hub) own(c *conn) bool {
	if h.owners[c.who] == nil {
		h.owners[c.who] = map[*conn]struct{}{}
	}
	h.owners[c.who][c] = struct{}{}

	return len(h.owners[c.who]) == 1
}

func (h *Hub) disown(c *conn) bool {
	delete(h.owners[c.who], c)
	if len(h.owners[c.who]) == 0 {
		delete(h.owners, c.who)
		return true
	}

	return false
}

func (h *Hub) isOnline(who string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	return len(h.owners[who]) > 0
}

// listContacts fills in each contact's live online and symmetric photo status.
func (h *Hub) listContacts(who string) []ContactInfo {
	list := h.people.List(who)
	myPhoto := h.hasPhoto(who)
	h.mu.Lock()
	for i := range list {
		list[i].Online = len(h.owners[list[i].Other]) > 0
	}
	h.mu.Unlock()
	if myPhoto {
		for i := range list {
			list[i].Photo = h.hasPhoto(list[i].Other)
		}
	}

	return list
}

// notifyPresence tells every online contact of who that they came or left.
func (h *Hub) notifyPresence(who string, online bool) {
	h.mu.Lock()
	empty := len(h.owners) == 0 || (len(h.owners) == 1 && len(h.owners[who]) > 0)
	h.mu.Unlock()
	if empty {
		return
	}
	for _, k := range h.people.List(who) {
		h.tell(k.Other, Message{Type: TypePresence, Contact: k.ID, Online: online})
	}
}

// tell sends m to every live connection of owner who.
func (h *Hub) tell(who string, m Message) {
	h.mu.Lock()
	conns := make([]*conn, 0, len(h.owners[who]))
	for c := range h.owners[who] {
		conns = append(conns, c)
	}
	h.mu.Unlock()

	for _, c := range conns {
		c.send(m)
	}
}
