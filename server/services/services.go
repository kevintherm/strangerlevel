package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/models"
	"app/realtime"
)

type Services struct {
	Realtime *realtime.Hub
	Stats    *models.Stats
	Google   bool // signing in with Google is set up
}

func New(env *config.Env, app *laravel.App) Services {
	ctx := app.Context(context.Background())

	counts := models.NewStats(ctx)

	return Services{
		Realtime: realtime.NewHub(models.NewSafety(ctx), models.NewRooms(ctx), counts, models.NewContacts(ctx)),
		Stats:    counts,
		Google:   env.String("GOOGLE_CLIENT_ID", "") != "",
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
