package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestBoardPageRendersWalkingSkeleton(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	mountain := models.Mountain{
		NameEN:     "Odaigahara",
		NameJA:     "大台ヶ原山",
		Reading:    "おおだいがはらやま",
		ElevationM: 1695,
		Lat:        34.1833,
		Lon:        136.1000,
		Prefecture: "Nara / Mie",
		Range:      "Kii Mountains",
		Region:     "Kansai",
	}
	if err := model.Create(ctx, &mountain); err != nil {
		t.Fatalf("create mountain: %v", err)
	}

	snapshot := models.ForecastSnapshot{
		MountainID:     mountain.ID,
		FetchedAt:      time.Now().UTC(),
		TempC:          4.2,
		WindSpeedMS:    8.5,
		FreezingLevelM: 2100,
		WeatherCode:    2,
	}
	if err := model.Create(ctx, &snapshot); err != nil {
		t.Fatalf("create snapshot: %v", err)
	}

	client.Get("/").
		AssertOK().
		AssertInertia("Board").
		AssertProp("title", "Hyaku-meizan Board").
		AssertProp("mountains.0.name_en", "Odaigahara").
		AssertProp("mountains.0.latest_snapshot.temp_c", 4.2)
}
