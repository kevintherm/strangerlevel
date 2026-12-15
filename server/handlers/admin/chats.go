package admin

import (
	"log/slog"
	"net/http"

	"go.laravel.com/web"

	"app/domain/level"
	"app/handlers/device"
	"app/services"
)

// Chats lists the chats running now, the admin's own first, with the turns
// each level starts at.
func Chats(r *web.Request) *web.Response {
	var levels []int
	for l := level.Strangers; l <= level.Max; l++ {
		levels = append(levels, level.Thresholds[l])
	}

	return web.JSON(map[string]any{
		"chats":  services.From(r).Realtime.Chats(device.ID(r)),
		"levels": levels,
	}).WithHeader("Cache-Control", "no-store")
}

// SetTurns moves a running chat to a number of turns: both its people see it
// level up (or down) like any other turn.
func SetTurns(r *web.Request) *web.Response {
	in, err := r.Bind[struct {
		Turns int `json:"turns"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	ref := r.PathValue("ref")
	if !services.From(r).Realtime.SetTurns(ref, in.Turns) {
		return web.Abort(http.StatusNotFound)
	}
	slog.InfoContext(r, "An admin set a chat's turns.", "chat", ref, "turns", in.Turns)

	return web.NoContent()
}
