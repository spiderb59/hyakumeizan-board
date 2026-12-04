// Package seeders populates initial and demo database records.
package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// All lists the registered database seeders.
var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	if _, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	}); err != nil {
		return err
	}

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
		return err
	}

	snapshot := models.ForecastSnapshot{
		MountainID:     mountain.ID,
		FetchedAt:      time.Now().UTC(),
		TempC:          4.2,
		WindSpeedMS:    8.5,
		FreezingLevelM: 2100,
		WeatherCode:    2,
	}
	return model.Create(ctx, &snapshot)
}
