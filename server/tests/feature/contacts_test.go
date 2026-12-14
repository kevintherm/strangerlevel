package feature_test

import (
	"testing"

	"go.laravel.com/auth/social"

	"app/domain/chat"
	"app/models"
	"app/realtime"
	"app/tests"
)

func saveTwo(t *testing.T, c *models.Contacts) (id int, a, b string) {
	t.Helper()
	id = c.Save(realtime.Saving{Device: "dev-a", Country: "ID"}, realtime.Saving{Device: "dev-b", Country: "SG"}, chat.SavedTurns{Count: 12, Last: 1, Started: true})
	if id == 0 {
		t.Fatal("the contact wasn't saved")
	}
	a, _ = c.Who("dev-a")
	b, _ = c.Who("dev-b")

	return id, a, b
}

func TestSavingTwiceKeepsOneContact(t *testing.T) {
	c := models.NewContacts(tests.New(t).Context())
	id, a, b := saveTwo(t, c)
	again, _, _ := saveTwo(t, c)

	if again != id {
		t.Fatalf("saved again as %d, want %d", again, id)
	}
	list := c.List(a)
	if len(list) != 1 || list[0].Country != "SG" || list[0].Level != 2 || list[0].Next != 40 || list[0].Other != b {
		t.Fatalf("a's list: %+v", list)
	}
	if c.List(b)[0].Country != "ID" {
		t.Fatal("b sees the wrong country")
	}
}

func TestAContactChatKeepsMessagesUnreadAndTurns(t *testing.T) {
	c := models.NewContacts(tests.New(t).Context())
	id, a, b := saveTwo(t, c)

	p, ok := c.Post(a, id, realtime.Note{ID: "m1", Text: "halo lagi"})
	if !ok || p.Other != b || !p.Counted || p.XP.Turns != 13 {
		t.Fatalf("posted %+v %v", p, ok)
	}
	if again, _ := c.Post(a, id, realtime.Note{ID: "m1", Text: "halo lagi"}); again.Note.Seq != p.Note.Seq || again.Counted {
		t.Fatal("a resend must confirm the same message, without a turn")
	}
	if _, ok := c.Post("d:stranger", id, realtime.Note{ID: "x", Text: "hai"}); ok {
		t.Fatal("someone else wrote to the contact")
	}
	if _, ok := c.Post(b, id, realtime.Note{ID: "r1", Text: "eh hai", Re: 999}); ok {
		t.Fatal("replied to a message that isn't there")
	}

	if got := c.List(b)[0]; got.Unread != 1 || got.Last == nil || got.Last.Text != "halo lagi" || got.Last.From != "them" {
		t.Fatalf("b's list before reading: %+v", got)
	}
	c.Read(b, id, p.Note.Seq)
	if c.List(b)[0].Unread != 0 || c.List(a)[0].Unread != 0 {
		t.Fatal("read messages still unread")
	}

	if _, ok := c.React(b, id, p.Note.Seq, "😂"); !ok {
		t.Fatal("couldn't react")
	}
	notes, more, ok := c.History(a, id, 0)
	if !ok || more || len(notes) != 1 || notes[0].Reacts[b] != "😂" || notes[0].Message(id, a).From != "me" {
		t.Fatalf("a's history: %+v", notes)
	}
	if _, _, ok := c.History("d:stranger", id, 0); ok {
		t.Fatal("someone else read the history")
	}

	if !c.Rename(a, id, "Anak Bandung") || c.List(a)[0].Name != "Anak Bandung" || c.List(b)[0].Name != "" {
		t.Fatal("a private name must stay private")
	}
}

func TestForgettingDeletesItForBothAndAReportBlocks(t *testing.T) {
	client := tests.New(t)
	c := models.NewContacts(client.Context())
	s := models.NewSafety(client.Context())
	id, a, b := saveTwo(t, c)
	c.Post(b, id, realtime.Note{ID: "m1", Text: "jualan followers murah"})

	if other, ok := c.Forget(a, id, realtime.TypeReport, "spam"); !ok || other != b {
		t.Fatalf("forget: %q %v", other, ok)
	}
	if len(c.List(a)) != 0 || len(c.List(b)) != 0 {
		t.Fatal("the contact is still there")
	}
	if !s.Blocked("dev-a", "dev-b") {
		t.Fatal("a report must block")
	}
	client.AssertDatabaseHas("reports", map[string]any{"reported": models.Key("dev-b"), "reason": "spam"})
	client.AssertDatabaseCount("contact_messages", 0)
}

func TestSigningInBringsContactsAlong(t *testing.T) {
	client := tests.New(t)
	c := models.NewContacts(client.Context())
	id, _, b := saveTwo(t, c)

	phone := client.WithCookie("device", "dev-a")
	phone.FakeSocial(social.Google, &social.Profile{ID: "google-sub-1"}).
		WithoutRedirects().Get("/auth/google/callback").AssertRedirect("/?contacts=signed")

	who, signed := c.Who("dev-a")
	if !signed || who == "d:"+models.Key("dev-a") {
		t.Fatalf("after signing in: %q %v", who, signed)
	}
	if list := c.List(who); len(list) != 1 || list[0].ID != id || list[0].Other != b {
		t.Fatalf("the account's contacts: %+v", list)
	}
	// Another phone, same Google account: same contacts.
	if err := models.SignIn(client.Context(), "dev-new", "google-sub-1"); err != nil {
		t.Fatal(err)
	}
	if w, _ := c.Who("dev-new"); w != who {
		t.Fatal("a second phone got another owner")
	}

	c.SignOut("dev-a")
	if _, signed := c.Who("dev-a"); signed {
		t.Fatal("still signed in")
	}
	client.FakeSocialDenied(social.Google).WithoutRedirects().Get("/auth/google/callback").AssertRedirect("/?contacts")
}

func TestOnlyTheTwoPeopleHearAVoiceNote(t *testing.T) {
	client := tests.New(t)
	c := models.NewContacts(client.Context())
	id, a, _ := saveTwo(t, c)
	p, ok := c.Post(a, id, realtime.Note{ID: "v1", Ms: 3000, Audio: []byte("bundle")})
	if !ok {
		t.Fatal("voice note not kept")
	}
	seq := itoa(p.Note.Seq)

	client.WithCookie("device", "dev-b").Get("/voice/" + seq).AssertOK().AssertSee("bundle")
	client.WithCookie("device", "dev-c").Get("/voice/" + seq).AssertNotFound()
}
