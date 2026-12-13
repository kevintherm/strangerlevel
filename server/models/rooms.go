package models

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/realtime"
)

// Rooms carries chats across a restart. Each is encrypted with the app key,
// which both copies of the app share, and lives only until it is picked up
// or its hold runs out.
type Rooms struct {
	ctx context.Context // carries the application, and so the database
}

func NewRooms(ctx context.Context) *Rooms {
	return &Rooms{ctx: ctx}
}

var _ realtime.Saved = (*Rooms)(nil)

func (r *Rooms) Save(rooms []realtime.SavedRoom) error {
	return db.Transaction(r.ctx, func(ctx context.Context) error {
		if err := PruneRooms(ctx); err != nil {
			return err
		}
		for _, rm := range rooms {
			sealed, err := crypt.Encrypt(ctx, rm)
			if err != nil {
				return err
			}
			_, err = db.Exec(ctx, "insert into saved_rooms (device_a, device_b, room, expires_at) values (?, ?, ?, ?)",
				Key(rm.Seats[0].Device), Key(rm.Seats[1].Device), sealed, expires(rm))
			if err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *Rooms) Take(device string) (realtime.SavedRoom, bool) {
	k := Key(device)
	sealed, err := db.SelectOne[string](r.ctx,
		"delete from saved_rooms where id = (select id from saved_rooms where (device_a = ? or device_b = ?) and expires_at > ? limit 1) returning room",
		k, k, date.Now(r.ctx))
	if err != nil {
		if !db.IsNotFound(err) {
			slog.ErrorContext(r.ctx, "Couldn't take a saved room.", "error", err)
		}
		return realtime.SavedRoom{}, false
	}
	rm, err := crypt.Decrypt[realtime.SavedRoom](r.ctx, sealed)
	if err != nil {
		slog.ErrorContext(r.ctx, "Couldn't open a saved room.", "error", err)
		return realtime.SavedRoom{}, false
	}

	return rm, true
}

// PruneRooms deletes saved rooms nobody came back to.
func PruneRooms(ctx context.Context) error {
	_, err := db.Exec(ctx, "delete from saved_rooms where expires_at <= ?", date.Now(ctx))

	return err
}

// expires is when the later of the two seats is given up.
func expires(rm realtime.SavedRoom) time.Time {
	a, b := rm.Seats[0].Until, rm.Seats[1].Until
	if b.After(a) {
		return b
	}

	return a
}
