package online

import (
	"go.laravel.com/web"

	"app/services"
)

// Show reports how many people are connected and the visitor's country,
// which Cloudflare puts in CF-IPCountry. The IP itself is never stored.
func Show(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"online":  services.From(r).Realtime.Online(),
		"country": r.Header.Get("CF-IPCountry"),
		"google":  services.From(r).Google,
		"ga":      services.From(r).GA,
	}).WithHeader("Cache-Control", "no-store")
}
