package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/realtime"
)

type Services struct {
	Realtime *realtime.Hub
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Realtime: realtime.NewHub(),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
