// Package seeders populates initial and demo database records.
package seeders

import (
	"context"
	_ "embed"
	"encoding/json"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services/scoring"
)

//go:embed mountains.json
var mountainsJSON []byte

//go:embed season_windows.json
var seasonWindowsJSON []byte

type seasonSeedRow struct {
	NameEN          string `json:"name_en"`
	TypicalStart    string `json:"typical_start"`
	TypicalEnd      string `json:"typical_end"`
	WinterClosed    bool   `json:"winter_closed"`
	Restricted      bool   `json:"restricted"`
	RestrictionNote string `json:"restriction_note"`
	OfficialURL     string `json:"official_url"`
}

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

	hashedPassword, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}
	if _, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Admin"
		user.Email = "admin@hyakumeizan.local"
		user.Password = hashedPassword
	}); err != nil {
		return err
	}

	var rows []models.Mountain
	if err := json.Unmarshal(mountainsJSON, &rows); err != nil {
		return err
	}

	var seasonRows []seasonSeedRow
	if err := json.Unmarshal(seasonWindowsJSON, &seasonRows); err != nil {
		return err
	}
	seasonByEN := make(map[string]seasonSeedRow, len(seasonRows))
	for _, sr := range seasonRows {
		seasonByEN[sr.NameEN] = sr
	}

	var odaigahara models.Mountain
	var odaigaharaWindow models.SeasonWindow
	for i := range rows {
		m := rows[i]
		m.ID = 0
		if err := model.Create(ctx, &m); err != nil {
			return err
		}

		sr := seasonByEN[m.NameEN]
		w := models.SeasonWindow{
			MountainID:      m.ID,
			TypicalStart:    sr.TypicalStart,
			TypicalEnd:      sr.TypicalEnd,
			WinterClosed:    sr.WinterClosed,
			Restricted:      sr.Restricted,
			RestrictionNote: sr.RestrictionNote,
			OfficialURL:     sr.OfficialURL,
		}
		if err := model.Create(ctx, &w); err != nil {
			return err
		}

		if m.NameEN == "Odaigahara" {
			odaigahara = m
			odaigaharaWindow = w
		}
	}

	if odaigahara.ID == 0 {
		return nil
	}

	now := time.Now().UTC()
	snapshot := models.ForecastSnapshot{
		MountainID:     odaigahara.ID,
		FetchedAt:      now,
		TempC:          4.2,
		WindSpeedMS:    8.5,
		FreezingLevelM: 2100,
		WeatherCode:    2,
	}
	if err := model.Create(ctx, &snapshot); err != nil {
		return err
	}

	res := scoring.EvaluateWeekend(snapshot, odaigahara, odaigaharaWindow, now)
	reasonsBytes, err := json.Marshal(res.Reasons)
	if err != nil {
		return err
	}
	ws := models.WeekendScore{
		MountainID:  odaigahara.ID,
		SnapshotID:  snapshot.ID,
		Score:       res.Score,
		Badge:       string(res.Badge),
		ReasonsJSON: string(reasonsBytes),
		ComputedAt:  now,
	}
	if err := model.Create(ctx, &ws); err != nil {
		return err
	}

	climb := models.Climb{
		MountainID:   odaigahara.ID,
		ClimbedAt:    time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC),
		SpotGuideURL: "https://travel-transit.com/",
		VideoURL:     "https://www.youtube.com/@travel-transit",
		Notes:        "Mountain 1 of 100 — Odaigahara",
	}
	return model.Create(ctx, &climb)
}
