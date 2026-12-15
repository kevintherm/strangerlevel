package models

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/domain/safety"
	"app/realtime"
)

// AdminReport is a report as the admin dashboard shows it. The device is
// only a short piece of its hash: enough to tell reports apart.
type AdminReport struct {
	ID        int64                      `json:"id"`
	At        time.Time                  `json:"at"`
	Reason    string                     `json:"reason"`
	Device    string                     `json:"device"`
	Reporters int                        `json:"reporters"` // different devices in the last safety.BanWindow
	Earlier   int                        `json:"earlier"`   // reports against the same device before this one
	Status    string                     `json:"status"`    // "", banned or ignored
	Messages  []realtime.ReportedMessage `json:"messages"`
}

// Short is the piece of a hashed device ID the dashboard shows.
func Short(key string) string { return key[:min(8, len(key))] }

// AdminReports returns the reports still kept, newest first: only the ones
// nobody acted on yet unless all.
func AdminReports(ctx context.Context, all bool) ([]AdminReport, error) {
	type row struct {
		ID        int64
		Reported  string
		Reason    string
		Messages  string
		CreatedAt time.Time
		Status    string
	}
	where := "where status = ''"
	if all {
		where = ""
	}
	rows, err := db.Select[row](ctx, "select id, reported, reason, messages, created_at, status from reports "+where+" order by created_at desc limit 200")
	if err != nil {
		return nil, err
	}

	out := make([]AdminReport, 0, len(rows))
	for _, r := range rows {
		a := AdminReport{ID: r.ID, At: r.CreatedAt, Reason: r.Reason, Device: Short(r.Reported), Status: r.Status}
		if err := json.Unmarshal([]byte(r.Messages), &a.Messages); err != nil {
			return nil, err
		}
		reporters, err := db.SelectOne[int64](ctx, "select count(distinct reporter) from reports where reported = ? and created_at > ?",
			r.Reported, date.Now(ctx).Add(-safety.BanWindow))
		if err != nil {
			return nil, err
		}
		earlier, err := db.SelectOne[int64](ctx, "select count(*) from reports where reported = ? and id < ?", r.Reported, r.ID)
		if err != nil {
			return nil, err
		}
		a.Reporters, a.Earlier = int(reporters), int(earlier)
		out = append(out, a)
	}

	return out, nil
}

// IgnoreReport marks a report checked, with nothing done.
func IgnoreReport(ctx context.Context, id int64) (bool, error) {
	res, err := db.Exec(ctx, "update reports set status = 'ignored' where id = ?", id)

	return affected(res, err)
}

// BanReported bans the device a report is about for safety.BanFor, and marks
// its reports nobody acted on yet. They find out the next time they look for
// someone.
func BanReported(ctx context.Context, id int64) (bool, error) {
	ok := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		type row struct{ Reported, Reason string }
		r, err := db.SelectOne[row](ctx, "select reported, reason from reports where id = ?", id)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		ok = true
		now := date.Now(ctx)
		if _, err := db.Exec(ctx, "delete from bans where device = ?", r.Reported); err != nil {
			return err
		}
		_, err = db.Exec(ctx, "insert into bans (device, until, created_at, source, reason) values (?, ?, ?, 'admin', ?)",
			r.Reported, now.Add(safety.BanFor), now, r.Reason)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, "update reports set status = 'banned' where reported = ? and (status = '' or id = ?)", r.Reported, id)

		return err
	})

	return ok && err == nil, err
}

func affected(res interface{ RowsAffected() (int64, error) }, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()

	return n > 0, err
}
