package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/account"
	"app/handlers/admin"
	"app/handlers/online"
	"app/handlers/photo"
	"app/handlers/socket"
	"app/handlers/spa"
	"app/handlers/voice"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/online", online.Show)
	route.Get("/auth/google/redirect", account.Redirect)
	route.Get("/auth/google/callback", account.Callback)
	route.Get("/voice/{seq}", voice.Show)
	route.Post("/photo", photo.Upload)
	route.Delete("/photo", photo.Remove)
	route.Get("/photo/me", photo.Me)
	route.Get("/photo/peer", photo.Peer)
	route.Get("/photo/contact/{id}", photo.Contact)

	route.Get("/admin/claim/{code}", admin.Claim)
	api := route.Prefix("/admin/api").Middleware(admin.Only{})
	api.Get("/me", admin.Me)
	api.Get("/stats", admin.Stats)
	api.Get("/chats", admin.Chats)
	api.Post("/chats/{ref}", admin.SetTurns)
	api.Get("/reports", admin.Reports)
	api.Post("/reports/{id}/ban", admin.Ban)
	api.Post("/reports/{id}/ignore", admin.Ignore)
	api.Get("/bans", admin.Bans)
	api.Delete("/bans/{id}", admin.Lift)

	// A route timeout flushes the response after the hub hijacks it, which panics...
	route.Get("/ws", socket.Connect).Timeout(0)

	route.Fallback(spa.Show)
}
