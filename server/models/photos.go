package models

import (
	"context"
	"log/slog"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/domain/photo"
	"app/realtime"
)

// Photos stores optional profile photos and pre-blurred Lv 1–3 variants in SQLite.
type Photos struct {
	ctx context.Context
}

func NewPhotos(ctx context.Context) *Photos {
	return &Photos{ctx: ctx}
}

var _ realtime.Photos = (*Photos)(nil)

func (p *Photos) Has(who string) bool {
	return HasPhoto(p.ctx, who)
}

func HasPhoto(ctx context.Context, who string) bool {
	if who == "" {
		return false
	}
	n, err := db.SelectOne[int](ctx, "select 1 from photos where who = ?", who)
	if err != nil && !db.IsNotFound(err) {
		slog.ErrorContext(ctx, "Couldn't check a photo.", "error", err)
	}
	return err == nil && n == 1
}

func PutPhoto(ctx context.Context, who string, v photo.Variants) error {
	_, err := db.Exec(ctx, `insert into photos (who, img, lv1, lv2, lv3, updated_at) values (?, ?, ?, ?, ?, ?)
		on conflict (who) do update set img = excluded.img, lv1 = excluded.lv1, lv2 = excluded.lv2, lv3 = excluded.lv3, updated_at = excluded.updated_at`,
		who, v.Sharp, v.Lv1, v.Lv2, v.Lv3, date.Now(ctx))
	return err
}

func DeletePhoto(ctx context.Context, who string) error {
	_, err := db.Exec(ctx, "delete from photos where who = ?", who)
	return err
}

// GetPhoto returns the owner's JPEG bytes at the blur level lv (1–4).
func GetPhoto(ctx context.Context, who string, lv int) ([]byte, bool) {
	col := "img"
	switch {
	case lv <= 1:
		col = "lv1"
	case lv == 2:
		col = "lv2"
	case lv == 3:
		col = "lv3"
	}
	data, err := db.SelectOne[[]byte](ctx, "select "+col+" from photos where who = ?", who)
	if err != nil {
		if !db.IsNotFound(err) {
			slog.ErrorContext(ctx, "Couldn't read a photo.", "error", err)
		}
		return nil, false
	}
	return data, len(data) > 0
}

// ContactPhoto enforces symmetry: returns contact id's photo at that contact's
// level only when both who and the contact have uploaded a photo.
func ContactPhoto(ctx context.Context, who string, id int) ([]byte, bool) {
	if !HasPhoto(ctx, who) {
		return nil, false
	}
	c := NewContacts(ctx)
	k, ok := c.own(ctx, who, id)
	if !ok {
		return nil, false
	}
	other := k.owner(k.side(who).Other())
	t := k.turns()
	return GetPhoto(ctx, other, int(t.Level()))
}
