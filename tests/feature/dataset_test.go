package feature_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/model"

	"app/database/seeders"
	"app/models"
	"app/tests"
)

type mountainSeedRow struct {
	ID         int64   `json:"id"`
	NameEN     string  `json:"name_en"`
	NameJA     string  `json:"name_ja"`
	Reading    string  `json:"reading"`
	ElevationM int     `json:"elevation_m"`
	Lat        float64 `json:"lat"`
	Lon        float64 `json:"lon"`
	Prefecture string  `json:"prefecture"`
	Range      string  `json:"range"`
	Region     string  `json:"region"`
}

func TestMountainsDatasetJSONIsValid(t *testing.T) {
	path := filepath.Join("..", "..", "database", "seeders", "mountains.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read mountains.json: %v", err)
	}

	var rows []mountainSeedRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatalf("unmarshal mountains.json: %v", err)
	}

	if len(rows) != 100 {
		t.Fatalf("want 100 mountains, got %d", len(rows))
	}

	seenIDs := make(map[int64]bool, 100)
	seenJA := make(map[string]bool, 100)
	for _, m := range rows {
		if m.ID < 1 || m.ID > 100 || seenIDs[m.ID] {
			t.Errorf("invalid or duplicate id: %d (%s)", m.ID, m.NameEN)
		}
		seenIDs[m.ID] = true

		if m.NameJA == "" || seenJA[m.NameJA] {
			t.Errorf("invalid or duplicate name_ja: %q (id=%d)", m.NameJA, m.ID)
		}
		seenJA[m.NameJA] = true

		if m.NameEN == "" || m.Reading == "" || m.Prefecture == "" || m.Range == "" || m.Region == "" {
			t.Errorf("missing required text field on id=%d (%s)", m.ID, m.NameEN)
		}
		if m.ElevationM < 500 || m.ElevationM > 3776 {
			t.Errorf("elevation out of range on %s: %d m", m.NameEN, m.ElevationM)
		}
		if m.Lat < 24.0 || m.Lat > 46.0 || m.Lon < 122.0 || m.Lon > 146.0 {
			t.Errorf("coordinates outside Japan bbox on %s: (%f, %f)", m.NameEN, m.Lat, m.Lon)
		}
	}
}

func TestSeederPopulatesAll100Mountains(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	for _, s := range seeders.All {
		if err := s.Run(ctx); err != nil {
			t.Fatalf("run seeder %s: %v", s.Name, err)
		}
	}

	mountains, err := model.Query[models.Mountain]().OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatalf("query mountains: %v", err)
	}
	if len(mountains) != 100 {
		t.Fatalf("want 100 seeded mountains, got %d", len(mountains))
	}
}
