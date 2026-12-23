package commands

import (
	"context"

	"go.laravel.com/schedule"
)

// Schedule adds the site's own tasks to Pannier's: a backup of the database
// and the media files every night, in storage/backups, keeping the newest 14.
func Schedule(_ context.Context, s *schedule.Schedule) {
	s.Command("pannier:backup --keep 14").DailyAt("02:30")
}
