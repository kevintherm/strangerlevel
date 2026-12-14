package realtime

import "app/domain/chat"

func (r *room) seatOf(device string) (*seat, chat.Seat) {
	for i, s := range r.seats {
		if s.device == device {
			return s, chat.Seat(i)
		}
	}

	return nil, 0
}

func (r *room) hasAnyKey() bool {
	return r.seats[0].key != "" || r.seats[1].key != ""
}

func (r *room) keysReady() bool {
	return r.seats[0].key != "" && r.seats[1].key != ""
}

func (r *room) send(to chat.Seat, m Message) {
	if c := r.seats[to].conn; c != nil {
		c.send(m)
	}
}
