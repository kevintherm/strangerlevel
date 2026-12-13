package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/online"
	"app/handlers/socket"
	"app/handlers/spa"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/online", online.Show)
	route.Get("/ws", socket.Connect)

	route.Fallback(spa.Show)
}
