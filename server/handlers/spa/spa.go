// Package spa serves the Svelte app's index.html for every path that isn't
// a route or a file in public/, so the app's own router takes over.
package spa

import "go.laravel.com/web"

func Show(r *web.Request) *web.Response {
	return web.File("public/index.html").WithHeader("Cache-Control", "no-cache")
}
