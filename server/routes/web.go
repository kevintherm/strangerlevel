package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/account"
	"app/handlers/online"
	"app/handlers/socket"
	"app/handlers/spa"
	"app/handlers/voice"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/online", online.Show)
	route.Get("/auth/google/redirect", account.Redirect)
	route.Get("/auth/google/callback", account.Callback)
	route.Get("/voice/{seq}", voice.Show)
	// A route timeout flushes the response after the hub hijacks it, which panics...
	route.Get("/ws", socket.Connect).Timeout(0)

	route.Fallback(spa.Show)
}
