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
}

func New(env *config.Env, app *laravel.App) Services {
	ctx := app.Context(context.Background())

	counts := models.NewStats(ctx)

	return Services{
		Realtime: realtime.NewHub(models.NewSafety(ctx), models.NewRooms(ctx), counts),
		Stats:    counts,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
