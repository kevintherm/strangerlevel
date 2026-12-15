// Package admin is the owner's dashboard: the daily counts, chats running
// now, reports and bans. Only an admin gets anything; everyone else gets
// the same not-found answer as an address that doesn't exist. Someone
// becomes an admin by opening a link from `./app admin:link`.
package admin

import (
	"net/http"
	"net/url"
	"strconv"

	"go.laravel.com/web"

	"app/handlers/device"
	"app/models"
)

// Only lets admins through.
type Only struct{}

func (Only) Handle(r *web.Request, next web.Next) *web.Response {
	if who, ok := who(r); !ok || !models.IsAdmin(r, who) {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}

// Claim makes this browser's owner (its Google account once signed in, else
// the device) an admin, if the link is still good.
func Claim(r *web.Request) *web.Response {
	who, ok := who(r)
	if !ok && r.URL.Query().Get("again") == "" {
		// A browser that never opened the app has no device yet: this
		// answer gives it one (device.Ensure), and it comes straight back.
		return web.Redirect("/admin/claim/" + url.PathEscape(r.PathValue("code")) + "?again=1")
	}
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	claimed, err := models.ClaimAdmin(r, r.PathValue("code"), who)
	if err != nil {
		return web.Fail(err)
	}
	if !claimed {
		return web.Abort(http.StatusNotFound)
	}

	return web.Redirect("/admin")
}

// Me answers the dashboard's first question: may this browser be here.
func Me(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"device": models.Short(models.Key(device.ID(r)))})
}

func who(r *web.Request) (string, bool) {
	id := device.ID(r)
	if id == "" {
		return "", false
	}
	who, _ := models.NewContacts(r).Who(id)

	return who, true
}

func pathID(r *web.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	return id, err == nil && id > 0
}

// done answers an action: 204 when it happened, 404 when there was nothing to act on.
func done(ok bool, err error) *web.Response {
	switch {
	case err != nil:
		return web.Fail(err)
	case !ok:
		return web.Abort(http.StatusNotFound)
	}

	return web.NoContent()
}
