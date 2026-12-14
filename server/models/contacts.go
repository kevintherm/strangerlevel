package models

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/domain/chat"
	"app/realtime"
)

// Contacts stores saved contacts and their chats for the realtime hub. An
// owner ("who") is a hashed device, or a hashed Google account ID once the
// device signed in: never a raw ID, an email or a name.
type Contacts struct {
	ctx context.Context // carries the application, and so the database
}

func NewContacts(ctx context.Context) *Contacts {
	return &Contacts{ctx: ctx}
}

var _ realtime.Contacts = (*Contacts)(nil)

// contact is one row of contacts: the pair, as a and b.
type contact struct {
	ID         int
	A, B       string
	DeviceA    string
	DeviceB    string
	NameA      string
	NameB      string
	CountryA   string
	CountryB   string
	Turns      int
	LastSide   int
	LastTurnAt *time.Time
	ReadA      int
	ReadB      int
	UpdatedAt  time.Time
	Unread     int // only from List
}

// side is who's seat in k: 0 for a, 1 for b.
func (k contact) side(who string) chat.Seat {
	if k.B == who {
		return 1
	}

	return 0
}

func (k contact) owner(s chat.Seat) string { return [2]string{k.A, k.B}[s] }

func (k contact) turns() chat.Turns {
	var at time.Time
	if k.LastTurnAt != nil {
		at = *k.LastTurnAt
	}

	return chat.RestoreTurns(chat.SavedTurns{Count: k.Turns, Last: chat.Seat(k.LastSide), LastAt: at, Started: k.Turns > 0})
}

func (c *Contacts) Save(a, b realtime.Saving, turns chat.SavedTurns) int {
	wa, _ := c.Who(a.Device)
	wb, _ := c.Who(b.Device)
	id, err := db.SelectOne[int](c.ctx, "select id from contacts where (a = ? and b = ?) or (a = ? and b = ?)", wa, wb, wb, wa)
	if err == nil {
		return id
	}
	if !db.IsNotFound(err) {
		c.fail("find a contact", err)
		return 0
	}
	now := date.Now(c.ctx)
	var last *time.Time
	if turns.Started {
		last = &turns.LastAt
	}
	id, err = db.SelectOne[int](c.ctx, `insert into contacts (a, b, device_a, device_b, country_a, country_b,
		turns, last_side, last_turn_at, created_at, updated_at) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) returning id`,
		wa, wb, Key(a.Device), Key(b.Device), a.Country, b.Country, turns.Count, int(turns.Last), last, now, now)
	if err != nil {
		c.fail("save a contact", err)
	}

	return id
}

func (c *Contacts) List(who string) []realtime.ContactInfo {
	rows, err := db.Select[contact](c.ctx, `select k.*, (select count(*) from contact_messages m where m.contact_id = k.id
		and m.side = (case when k.a = ? then 1 else 0 end) and m.id > (case when k.a = ? then k.read_a else k.read_b end)) as unread
		from contacts k where k.a = ? or k.b = ? order by k.updated_at desc`, who, who, who, who)
	if err != nil {
		c.fail("list contacts", err)
	}
	list := make([]realtime.ContactInfo, 0, len(rows))
	for _, k := range rows {
		list = append(list, c.info(k, who))
	}

	return list
}

func (c *Contacts) info(k contact, who string) realtime.ContactInfo {
	s := k.side(who)
	t := k.turns()
	info := realtime.ContactInfo{
		ID: k.ID, Name: [2]string{k.NameA, k.NameB}[s], Country: [2]string{k.CountryB, k.CountryA}[s],
		Level: int(t.Level()), Turns: t.Count(), Start: t.Start(), Next: t.Next(),
		Unread: k.Unread, At: k.UpdatedAt.UnixMilli(), Other: k.owner(s.Other()),
	}
	last, err := db.Select[note](c.ctx, "select "+noteColumns+" from contact_messages where contact_id = ? order by id desc limit 1", k.ID)
	if err != nil {
		c.fail("read a contact's last message", err)
	}
	if len(last) > 0 {
		m := last[0].note(k).Message(k.ID, who)
		info.Last = &m
	}

	return info
}

// own is contact id, if who is one of its two people.
func (c *Contacts) own(ctx context.Context, who string, id int) (contact, bool) {
	k, err := db.SelectOne[contact](ctx, "select * from contacts where id = ? and (a = ? or b = ?)", id, who, who)
	if err != nil && !db.IsNotFound(err) {
		c.fail("read a contact", err)
	}

	return k, err == nil
}

func (c *Contacts) Read(who string, id, seq int) {
	_, err := db.Exec(c.ctx, `update contacts set read_a = case when a = ? then max(read_a, ?) else read_a end,
		read_b = case when b = ? then max(read_b, ?) else read_b end where id = ? and (a = ? or b = ?)`,
		who, seq, who, seq, id, who, who)
	if err != nil {
		c.fail("mark a contact read", err)
	}
}

func (c *Contacts) Rename(who string, id int, name string) bool {
	res, err := db.Exec(c.ctx, `update contacts set name_a = case when a = ? then ? else name_a end,
		name_b = case when b = ? then ? else name_b end where id = ? and (a = ? or b = ?)`, who, name, who, name, id, who, who)
	if err != nil {
		c.fail("rename a contact", err)
		return false
	}
	n, _ := res.RowsAffected()

	return n > 0
}

func (c *Contacts) fail(what string, err error) {
	slog.ErrorContext(c.ctx, "Couldn't "+what+".", "error", err)
}
