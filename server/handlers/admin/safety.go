package admin

import (
	"log/slog"
	"net/http"

	"go.laravel.com/web"

	"app/domain/safety"
	"app/models"
)

// Reports lists the reports nobody acted on yet, or all of them with ?all=1.
func Reports(r *web.Request) *web.Response {
	reports, err := models.AdminReports(r, r.URL.Query().Get("all") == "1")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"reports": reports, "banAfter": safety.BanAfter}).WithHeader("Cache-Control", "no-store")
}

// Ban bans the device a report is about for 30 days.
func Ban(r *web.Request) *web.Response {
	id, ok := pathID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	banned, err := models.BanReported(r, id)
	if banned {
		slog.InfoContext(r, "An admin banned a reported device.", "report", id)
	}

	return done(banned, err)
}

// Ignore marks a report checked, with nothing done.
func Ignore(r *web.Request) *web.Response {
	id, ok := pathID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return done(models.IgnoreReport(r, id))
}

// Bans lists the bans still running.
func Bans(r *web.Request) *web.Response {
	bans, err := models.AdminBans(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"bans": bans, "banAfter": safety.BanAfter}).WithHeader("Cache-Control", "no-store")
}

// Lift ends a ban early.
func Lift(r *web.Request) *web.Response {
	id, ok := pathID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	lifted, err := models.LiftBan(r, id)
	if lifted {
		slog.InfoContext(r, "An admin lifted a ban.", "ban", id)
	}

	return done(lifted, err)
}
