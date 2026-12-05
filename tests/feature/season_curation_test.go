package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/seeders"
	"app/models"
	"app/tests"
)

func TestSeasonWindowsSeededForAll100Mountains(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	for _, s := range seeders.All {
		if err := s.Run(ctx); err != nil {
			t.Fatalf("run seeder %s: %v", s.Name, err)
		}
	}

	windows, err := model.Query[models.SeasonWindow]().OrderBy("mountain_id").Get(ctx)
	if err != nil {
		t.Fatalf("query season_windows: %v", err)
	}
	if len(windows) != 100 {
		t.Fatalf("want 100 season_windows, got %d", len(windows))
	}

	for _, w := range windows {
		if len(w.TypicalStart) != 5 || len(w.TypicalEnd) != 5 {
			t.Errorf("invalid MM-DD window on mountain %d: %q..%q", w.MountainID, w.TypicalStart, w.TypicalEnd)
		}
		if w.OfficialURL == "" {
			t.Errorf("missing official_url on mountain %d", w.MountainID)
		}
	}
}
