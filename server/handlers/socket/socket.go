// Package socket is the HTTP edge of the realtime layer: it checks who is
// connecting, then hands the connection to the hub.
package socket

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/device"
	"app/services"
)

func Connect(r *web.Request) *web.Response {
	id := device.ID(r)
	if id == "" {
		return web.Abort(http.StatusUnauthorized)
	}

	hub := services.From(r).Realtime

	return web.WrapHandler(http.HandlerFunc(func(w http.ResponseWriter, hr *http.Request) {
		hub.Serve(w, hr, id, country(hr.Header.Get("CF-IPCountry")))
	}))(r)
}

// country keeps Cloudflare's two-letter code; "XX" (unknown) and "T1" (Tor)
// become empty, so no flag is shown.
func country(code string) string {
	if len(code) != 2 || code == "XX" {
		return ""
	}
	for _, ch := range code {
		if ch < 'A' || ch > 'Z' {
			return ""
		}
	}

	return code
}
