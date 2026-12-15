package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// AdminBan is a ban still running, as the admin dashboard shows it.
type AdminBan struct {
	ID     int64     `json:"id"`
	Device string    `json:"device"`
	Until  time.Time `json:"until"`
	Source string    `json:"source"` // auto (enough reports) or admin
	Reason string    `json:"reason"` // the report's reason, when the admin banned
}

func AdminBans(ctx context.Context) ([]AdminBan, error) {
	bans, err := db.Select[AdminBan](ctx, "select id, device, until, source, reason from bans where until > ? order by until desc", date.Now(ctx))
	for i := range bans {
		bans[i].Device = Short(bans[i].Device)
	}

	return bans, err
}

// LiftBan ends every ban of the device ban id is about. Blocks stay: two
// people who blocked each other still never meet again.
func LiftBan(ctx context.Context, id int64) (bool, error) {
	res, err := db.Exec(ctx, "delete from bans where device = (select device from bans where id = ?)", id)

	return affected(res, err)
}
