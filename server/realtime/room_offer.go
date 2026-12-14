package realtime

import (
	"app/domain/chat"
	"app/domain/contact"
	"app/domain/level"
	"app/domain/stats"
)

// offerFrom handles a save (ask, or yes to the other's ask) or an unsave (take
// it back, or no) from seat from. Once both said yes, they're contacts.
func (r *room) offerFrom(from chat.Seat, save bool) {
	if !r.turns.Level().Allows(level.Contacts) {
		r.send(from, Message{Type: TypeError, Reason: ErrInvalid})
		return
	}
	var changed bool
	if save {
		changed = r.offer.Ask(from, r.log.Last())
	} else {
		changed = r.offer.Drop(from)
	}
	if !changed {
		r.send(from, r.offerMessage(from))
		return
	}

	if r.offer.For(from) == contact.Saved {
		a, b := r.seats[0], r.seats[1]
		r.contact = r.hub.people.Save(Saving{a.device, a.country}, Saving{b.device, b.country}, r.turns.Save())
		r.hub.count.Add(stats.ContactsSaved, 1)
	}
	for i := range r.seats {
		r.send(chat.Seat(i), r.offerMessage(chat.Seat(i)))
	}
}

func (r *room) offerMessage(to chat.Seat) Message {
	return Message{Type: TypeOffer, Offer: string(r.offer.For(to)), Contact: r.contact, After: r.offer.After()}
}
