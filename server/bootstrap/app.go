package bootstrap

import (
	"context"
	"errors"
	"math"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/handlers/device"
	"app/jobs"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(device.Ensure{})
		},

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,

		Commands: commands.All,
		Schedule: commands.Schedule,
		Jobs:     jobs.All,

		Services: laravel.BuildServices(services.New),
		Register: func(app *laravel.Registrar) error {
			app.SocialProvider(social.Google, google(app.Env()))
			return nil
		},
		Ticks: []laravel.Tick{realtimeHandoff, statsFlush},
	}
}

// realtimeHandoff only ever runs at shutdown: its interval never elapses.
// Laravel's graceful shutdown doesn't track hijacked WebSocket connections,
// so this is where the hub saves rooms and sends every phone to the new copy.
var realtimeHandoff = laravel.Tick{
	Name:          "realtime-handoff",
	Every:         time.Duration(math.MaxInt64),
	RunOnShutdown: true,
	When:          func(host laravel.Host) bool { return host.IsServer() },
	Run: func(ctx context.Context) error {
		s := services.From(ctx)
		err := s.Realtime.Handoff(ctx)

		return errors.Join(err, s.Stats.Flush(ctx))
	},
}

// statsFlush writes the day's counts every minute. The last ones are
// written by realtimeHandoff, after the rooms are saved.
var statsFlush = laravel.Tick{
	Name:  "stats-flush",
	Every: time.Minute,
	When:  func(host laravel.Host) bool { return host.IsServer() },
	Run: func(ctx context.Context) error {
		return services.From(ctx).Stats.Flush(ctx)
	},
}
