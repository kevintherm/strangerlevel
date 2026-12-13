package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_DEBUG":         "true",
			"DATABASE_URL":      "sqlite:storage/database.sqlite",
			"CACHE_STORE":       "memory",
			"OTEL_SDK_DISABLED": "true",
			"QUEUE_CONNECTION":  "sync",
			"SESSION_DRIVER":    "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
