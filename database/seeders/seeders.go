// Package seeders populates initial and demo database records.
package seeders

import (
	"context"
	_ "embed"
	"encoding/json"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

//go:embed mountains.json
var mountainsJSON []byte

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

	var rows []models.Mountain
	if err := json.Unmarshal(mountainsJSON, &rows); err != nil {
		return err
	}

	var odaigaharaID int64
	for i := range rows {
		m := rows[i]
		m.ID = 0 // let Postgres assign/keep sequence cleanly on fresh DB
		if err := model.Create(ctx, &m); err != nil {
			return err
		}
		if m.NameEN == "Odaigahara" {
			odaigaharaID = m.ID
		}
	}

	if odaigaharaID == 0 {
		return nil
	}

	snapshot := models.ForecastSnapshot{
		MountainID:     odaigaharaID,
		FetchedAt:      time.Now().UTC(),
		TempC:          4.2,
		WindSpeedMS:    8.5,
		FreezingLevelM: 2100,
		WeatherCode:    2,
	}
	return model.Create(ctx, &snapshot)
}
