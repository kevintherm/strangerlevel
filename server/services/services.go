package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/models"
	"app/realtime"
	"app/relay"
)

type Services struct {
	Realtime *realtime.Hub
	Stats    *models.Stats
	Google   bool   // signing in with Google is set up
	GA       string // the Google Analytics measurement ID, or empty: off
}

func New(env *config.Env, app *laravel.App) Services {
	ctx := app.Context(context.Background())

	counts := models.NewStats(ctx)
	hub := realtime.NewHub(models.NewSafety(ctx), models.NewRooms(ctx), counts, models.NewContacts(ctx))
	hub.UsePhotos(models.NewPhotos(ctx))
	if r := startRelay(env); r != nil {
		hub.UseRelay(r)
	}

	return Services{
		Realtime: hub,
		Stats:    counts,
		Google:   env.String("GOOGLE_CLIENT_ID", "") != "",
		GA:       MeasurementID(env.String("GA_MEASUREMENT_ID", "")),
	}
}

// startRelay runs the TURN relay for video calls when TURN_PUBLIC_IP is set.
// Without it, phones only try to reach each other directly.
func startRelay(env *config.Env) *relay.Relay {
	ip := env.String("TURN_PUBLIC_IP", "")
	if ip == "" {
		return nil
	}
	lo, hi, _ := strings.Cut(env.String("TURN_RELAY_PORTS", "49160-49400"), "-")
	minPort, _ := strconv.Atoi(lo)
	maxPort, _ := strconv.Atoi(hi)
	mac := hmac.New(sha256.New, []byte(env.String("APP_KEY", "")))
	mac.Write([]byte("turn"))

	r, err := relay.Start(relay.Config{
		PublicIP: ip, Host: env.String("TURN_HOST", ""), Port: env.Int("TURN_PORT", 3478),
		MinPort: minPort, MaxPort: maxPort, Secret: hex.EncodeToString(mac.Sum(nil)),
	})
	if err != nil {
		slog.Error("The video call relay didn't start; calls only connect directly.", "error", err)
		return nil
	}

	return r
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
