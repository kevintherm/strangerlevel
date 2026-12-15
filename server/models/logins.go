package models

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Who is the owner of device's contacts: its Google account once it signed
// in, else the device itself. Both hashed.
func (c *Contacts) Who(device string) (string, bool) {
	account, err := db.SelectOne[string](c.ctx, "select account from logins where device = ?", Key(device))
	if err == nil {
		return account, true
	}
	if !db.IsNotFound(err) {
		c.fail("read a login", err)
	}

	return "d:" + Key(device), false
}

func (c *Contacts) SignOut(device string) {
	if _, err := db.Exec(c.ctx, "delete from logins where device = ?", Key(device)); err != nil {
		c.fail("sign out", err)
	}
}

// SignIn links device to the Google account with ID sub. Contacts the
// device saved before signing in move into the account, and so does being
// an admin.
func SignIn(ctx context.Context, device, sub string) error {
	account, own := "g:"+Key(sub), "d:"+Key(device)

	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Exec(ctx, `insert into logins (device, account, created_at) values (?, ?, ?)
			on conflict (device) do update set account = excluded.account`, Key(device), account, date.Now(ctx))
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "update contacts set a = ? where a = ?", account, own); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "update contacts set b = ? where b = ?", account, own); err != nil {
			return err
		}
		// An admin who signs in stays one, on any phone.
		if _, err := db.Exec(ctx, "update or ignore admins set who = ? where who = ?", account, own); err != nil {
			return err
		}
		// Move any device-linked photo into the Google account.
		_, err = db.Exec(ctx, "update or ignore photos set who = ? where who = ?", account, own)

		return err
	})
}
