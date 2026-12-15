package realtime

import "app/domain/chat"

// Photos reports whether an owner has uploaded a profile photo.
type Photos interface {
	Has(who string) bool
}

// UsePhotos connects the photo store to the hub for symmetric reveal.
func (h *Hub) UsePhotos(p Photos) { h.photos = p }

func (h *Hub) hasPhoto(who string) bool {
	return h.photos != nil && who != "" && h.photos.Has(who)
}

func (r *room) seatWho(i chat.Seat) string {
	who, _ := r.hub.people.Who(r.seats[i].device)
	return who
}

func (r *room) bothPhotos() bool {
	if r.hub.photos == nil {
		return false
	}
	return r.hub.hasPhoto(r.seatWho(0)) && r.hub.hasPhoto(r.seatWho(1))
}

// PeerPhotoOwner returns the partner's owner ID and the current room level ONLY
// when both people in device's active stranger chat have uploaded a photo.
func (h *Hub) PeerPhotoOwner(device string) (otherWho string, lv int, ok bool) {
	rm := h.roomOf(device)
	if rm == nil || h.photos == nil {
		return "", 0, false
	}
	type res struct {
		who string
		lv  int
		ok  bool
	}
	ch := make(chan res, 1)
	rm.do(func() {
		s, i := rm.seatOf(device)
		if s == nil {
			ch <- res{}
			return
		}
		myWho, theirWho := rm.seatWho(i), rm.seatWho(i.Other())
		if !h.hasPhoto(myWho) || !h.hasPhoto(theirWho) {
			ch <- res{}
			return
		}
		ch <- res{who: theirWho, lv: int(rm.turns.Level()), ok: true}
	})
	select {
	case out := <-ch:
		return out.who, out.lv, out.ok
	case <-rm.done:
		return "", 0, false
	}
}

// PhotoChanged notifies who's devices, active stranger room, and online
// contacts after a photo is uploaded or deleted.
func (h *Hub) PhotoChanged(who string) {
	has := h.hasPhoto(who)
	h.tell(who, Message{Type: TypePhoto, Photo: has})

	// Update any stranger room where one of who's live devices is seated.
	h.mu.Lock()
	rooms := map[*room]struct{}{}
	for c := range h.owners[who] {
		if rm := h.rooms[c.device]; rm != nil {
			rooms[rm] = struct{}{}
		}
	}
	h.mu.Unlock()
	for rm := range rooms {
		rm.do(func() {
			both := rm.bothPhotos()
			for i := range rm.seats {
				seat := chat.Seat(i)
				rm.send(seat, Message{Type: TypePhoto, Photo: h.hasPhoto(rm.seatWho(seat)), PeerPhoto: both})
			}
		})
	}

	// Update online contacts on both sides.
	for _, k := range h.people.List(who) {
		both := has && h.hasPhoto(k.Other)
		h.tell(who, Message{Type: TypePhoto, Contact: k.ID, Photo: both})
		h.tell(k.Other, Message{Type: TypePhoto, Contact: k.ID, Photo: both})
	}
}
