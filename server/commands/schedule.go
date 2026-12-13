package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/models"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("prune-safety", models.PruneSafety).Daily()
	s.Call("prune-rooms", models.PruneRooms).Hourly()
}
