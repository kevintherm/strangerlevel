package models

import (
	"context"
	"crypto/rand"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// LinkFor is how long a link from admin:link lets someone in.
const LinkFor = 10 * time.Minute

// IsAdmin reports whether who (an owner from Contacts.Who) may open the admin
// dashboard.
func IsAdmin(ctx context.Context, who string) bool {
	n, err := db.SelectOne[int64](ctx, "select count(*) from admins where who = ?", who)

	return err == nil && n > 0
}

// NewAdminLink returns a code that makes whoever opens it an admin, once,
// within LinkFor. Only its hash is stored.
func NewAdminLink(ctx context.Context) (string, error) {
	code := rand.Text()
	_, err := db.Exec(ctx, "insert into admin_links (code, until) values (?, ?)", Key(code), date.Now(ctx).Add(LinkFor))

	return code, err
}

// ClaimAdmin makes who an admin if code is a link not used yet and not run out.
func ClaimAdmin(ctx context.Context, code, who string) (bool, error) {
	ok := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		res, err := db.Exec(ctx, "delete from admin_links where code = ? and until > ?", Key(code), now)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return err
		}
		ok = true
		_, err = db.Exec(ctx, "insert into admins (who, created_at) values (?, ?) on conflict do nothing", who, now)

		return err
	})

	return ok && err == nil, err
}

// ClearAdmins takes the dashboard away from everyone, and drops unused links.
func ClearAdmins(ctx context.Context) error {
	if _, err := db.Exec(ctx, "delete from admin_links"); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "delete from admins")

	return err
}
