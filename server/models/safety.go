// Package models is the app's persistence.
package models

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/domain/safety"
	"app/realtime"
)

// Safety stores blocks, reports and bans for the realtime hub. Device IDs
// are stored hashed, so the database never holds an ID that a cookie carries.
type Safety struct {
	ctx context.Context // carries the application, and so the database
}

func NewSafety(ctx context.Context) *Safety {
	return &Safety{ctx: ctx}
}

var _ realtime.Safety = (*Safety)(nil)

func (s *Safety) BannedUntil(device string) time.Time {
	until, err := db.SelectOne[time.Time](s.ctx,
		"select until from bans where device = ? order by until desc limit 1", Key(device))
	if err != nil && !db.IsNotFound(err) {
		s.fail("read a ban", err)
	}

	return until
}

func (s *Safety) Blocked(a, b string) bool {
	ka, kb := Key(a), Key(b)
	n, err := db.SelectOne[int64](s.ctx,
		"select count(*) from blocks where (device = ? and other = ?) or (device = ? and other = ?)", ka, kb, kb, ka)
	if err != nil {
		s.fail("read a block", err)
	}

	return n > 0
}

func (s *Safety) Block(by, other string) {
	if err := block(s.ctx, Key(by), Key(other)); err != nil {
		s.fail("save a block", err)
	}
}

func (s *Safety) Report(r realtime.Report) {
	messages, err := json.Marshal(r.Messages)
	if err != nil {
		s.fail("encode a report", err)
		return
	}
	by, against := Key(r.By), Key(r.Against)

	err = db.Transaction(s.ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		_, err := db.Exec(ctx, "insert into reports (reporter, reported, reason, messages, created_at) values (?, ?, ?, ?, ?)",
			by, against, r.Reason, string(messages), now)
		if err != nil {
			return err
		}
		if err := block(ctx, by, against); err != nil {
			return err
		}

		return banIfReported(ctx, against, now)
	})
	if err != nil {
		s.fail("save a report", err)
	}
}

func block(ctx context.Context, by, other string) error {
	_, err := db.Exec(ctx, "insert into blocks (device, other, created_at) values (?, ?, ?) on conflict do nothing",
		by, other, date.Now(ctx))

	return err
}

// banIfReported bans a device that enough different devices reported
// lately, unless it is banned already.
func banIfReported(ctx context.Context, device string, now time.Time) error {
	reporters, err := db.SelectOne[int64](ctx,
		"select count(distinct reporter) from reports where reported = ? and created_at > ?", device, now.Add(-safety.BanWindow))
	if err != nil || !safety.ShouldBan(int(reporters)) {
		return err
	}
	banned, err := db.SelectOne[int64](ctx, "select count(*) from bans where device = ? and until > ?", device, now)
	if err != nil || banned > 0 {
		return err
	}
	_, err = db.Exec(ctx, "insert into bans (device, until, created_at, source) values (?, ?, ?, 'auto')", device, now.Add(safety.BanFor), now)

	return err
}

// PruneSafety deletes reports past their keeping time and bans that ended.
// Blocks stay: two devices that blocked each other never meet again.
func PruneSafety(ctx context.Context) error {
	now := date.Now(ctx)
	if _, err := db.Exec(ctx, "delete from reports where created_at < ?", now.Add(-safety.KeepReports)); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "delete from bans where until < ?", now)

	return err
}

// Key is how a device ID is stored.
func Key(device string) string {
	sum := sha256.Sum256([]byte(device))

	return hex.EncodeToString(sum[:])
}

func (s *Safety) fail(what string, err error) {
	slog.ErrorContext(s.ctx, "Couldn't "+what+".", "error", err)
}
