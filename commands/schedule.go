package commands

import (
	"context"

	"go.laravel.com/schedule"
)

// Schedule registers recurring scheduled commands.
func Schedule(_ context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Command("weather:refresh").Cron("0 */3 * * *").WithoutOverlapping()
}
