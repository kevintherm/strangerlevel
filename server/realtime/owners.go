package realtime

// own and disown keep track of each contacts owner's live connections: a
// Google account may be open on several devices. Both run under h.mu.
func (h *Hub) own(c *conn) {
	if h.owners[c.who] == nil {
		h.owners[c.who] = map[*conn]struct{}{}
	}
	h.owners[c.who][c] = struct{}{}
}

func (h *Hub) disown(c *conn) {
	delete(h.owners[c.who], c)
	if len(h.owners[c.who]) == 0 {
		delete(h.owners, c.who)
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
