package realtime

// matchmaker pairs people in the order they arrived, skipping two devices
// when one blocked the other. Its queue belongs to its own goroutine;
// everyone else hands it work through ops.
type matchmaker struct {
	ops     chan func()
	queue   []*conn
	start   func(a, b *conn) (okA, okB bool)
	blocked func(a, b string) bool
}

func newMatchmaker(start func(a, b *conn) (bool, bool), blocked func(a, b string) bool) *matchmaker {
	m := &matchmaker{ops: make(chan func(), 256), start: start, blocked: blocked}
	go func() {
		for op := range m.ops {
			op()
		}
	}()

	return m
}

// join queues c, or seats it with the first person waiting.
func (m *matchmaker) join(c *conn) {
	m.ops <- func() {
		m.drop(func(q *conn) bool { return q.device == c.device })

		for i := 0; i < len(m.queue); i++ {
			other := m.queue[i]
			if m.blocked(other.device, c.device) {
				continue
			}
			okOther, okC := m.start(other, c)
			if !okOther {
				m.queue = append(m.queue[:i], m.queue[i+1:]...)
				i--
				continue
			}
			if okC {
				m.queue = append(m.queue[:i], m.queue[i+1:]...)
			}
			return // matched, or c itself can no longer be matched
		}

		m.queue = append(m.queue, c)
		c.send(Message{Type: TypeWaiting})
	}
}

// leave takes c out of the queue, if it is there.
func (m *matchmaker) leave(c *conn) {
	m.ops <- func() {
		m.drop(func(q *conn) bool { return q == c })
	}
}

func (m *matchmaker) drop(match func(*conn) bool) {
	kept := m.queue[:0]
	for _, q := range m.queue {
		if !match(q) {
			kept = append(kept, q)
		}
	}
	m.queue = kept
}
