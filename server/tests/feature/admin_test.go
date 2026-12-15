package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/domain/safety"
	"app/models"
	"app/realtime"
	"app/tests"
)

type adminBans struct {
	Bans []models.AdminBan `json:"bans"`
}

type adminReports struct {
	Reports []models.AdminReport `json:"reports"`
}

// admin is a browser that opened a link from admin:link.
func admin(t *testing.T) *laraveltest.Client {
	t.Helper()
	client := tests.New(t)
	code, err := models.NewAdminLink(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/admin/api/me").AssertNotFound()
	client.WithoutRedirects().Get("/admin/claim/" + code).AssertRedirect("/admin")
	client.Get("/admin/api/me").AssertOK()

	return client
}

func TestOnlyAnAdminLinkOpensTheDashboardAndOnlyOnce(t *testing.T) {
	client := admin(t)
	code, _ := models.NewAdminLink(client.Context())

	other := client.NewBrowser()
	other.Get("/admin/api/stats").AssertNotFound()
	other.Get("/admin/claim/wrong").AssertNotFound()
	other.WithoutRedirects().Get("/admin/claim/" + code).AssertRedirect("/admin")
	client.NewBrowser().Get("/admin/claim/" + code).AssertNotFound() // used up

	// A browser that never opened the app gets a device on the way in.
	fresh, _ := models.NewAdminLink(client.Context())
	first := client.NewBrowser()
	first.Get("/admin/claim/" + fresh).AssertOK()
	first.Get("/admin/api/me").AssertOK()

	client.Travel(models.LinkFor + 1)
	late, _ := models.NewAdminLink(client.Context())
	client.Travel(models.LinkFor + 1)
	client.NewBrowser().Get("/admin/claim/" + late).AssertNotFound()
}

func TestTheAdminBansAReportedDeviceAndLiftsTheBan(t *testing.T) {
	client := admin(t)
	s := models.NewSafety(client.Context())
	report := func(by string) {
		s.Report(realtime.Report{By: by, Against: "x", Reason: safety.Spam,
			Messages: []realtime.ReportedMessage{{From: "reported", Text: "beli followers", At: client.Now()}}})
	}
	report("a")
	report("b")

	client.Get("/admin/api/reports").AssertOK().
		AssertJSONCount("reports", 2).
		AssertJSONPath("banAfter", safety.BanAfter).
		AssertJSONPath("reports.0.reason", safety.Spam).
		AssertJSONPath("reports.0.device", models.Short(models.Key("x"))).
		AssertJSONPath("reports.0.reporters", 2).
		AssertJSONPath("reports.0.earlier", 1).
		AssertJSONPath("reports.0.messages.0.text", "beli followers")
	first := client.Get("/admin/api/reports").JSON[adminReports]().Reports[1].ID

	client.Post("/admin/api/reports/"+itoa(int(first))+"/ignore", nil).AssertNoContent()
	client.Get("/admin/api/reports").AssertJSONCount("reports", 1)
	latest := client.Get("/admin/api/reports").JSON[adminReports]().Reports[0].ID

	client.Post("/admin/api/reports/"+itoa(int(latest))+"/ban", nil).AssertNoContent()
	if s.BannedUntil("x").IsZero() {
		t.Fatal("the admin's ban didn't take")
	}
	client.Get("/admin/api/reports").AssertJSONCount("reports", 0)
	client.Get("/admin/api/reports?all=1").AssertJSONCount("reports", 2).AssertJSONPath("reports.0.status", "banned")

	bans := client.Get("/admin/api/bans").AssertOK().
		AssertJSONCount("bans", 1).
		AssertJSONPath("bans.0.source", "admin").
		AssertJSONPath("bans.0.reason", safety.Spam).
		JSON[adminBans]().Bans
	client.Delete("/admin/api/bans/" + itoa(int(bans[0].ID))).AssertNoContent()
	if !s.BannedUntil("x").IsZero() {
		t.Error("the ban wasn't lifted")
	}
	client.Delete("/admin/api/bans/" + itoa(int(bans[0].ID))).AssertNotFound()
}

func TestTheAdminSeesTheCountsAndNoChatsWhenNobodyTalks(t *testing.T) {
	client := admin(t)
	client.Get("/admin/api/stats?days=7").AssertOK().
		AssertJSONCount("days", 7).
		AssertJSONPath("online", 0)
	client.Get("/admin/api/chats").AssertOK().AssertJSONCount("chats", 0).AssertJSONPath("levels", []any{0.0, 12.0, 40.0, 100.0})
	client.PostJSON("/admin/api/chats/nope", map[string]any{"turns": 12}).AssertNotFound()
}
